// Program main discovers STIHL products and downloads every product manual PDF.
package main // Declare the executable package.

import ( // Import the standard library packages.
	"bufio"         // Buffer the PDF download stream.
	"bytes"         // Check the PDF file signature.
	"context"       // Cancel work when the user stops the program.
	"database/sql"  // Talk to the database.
	"encoding/json" // Decode API responses.
	"errors"        // Create and inspect error values.
	"fmt"           // Format text and errors.
	"io"            // Copy response data.
	"log/slog"      // Write structured log messages.
	"net/http"      // Send HTTP requests.
	"net/url"       // Escape and parse web addresses.
	"os"            // Work with files and process signals.
	"os/signal"     // Listen for the interrupt signal.
	"path"          // Extract file names from URL paths.
	"path/filepath" // Build operating system file paths.
	"strings"       // Manipulate text.
	"time"          // Control delays and timeouts.

	_ "modernc.org/sqlite" // Register the pure Go SQLite driver.
) // End of the import list.

const ( // Define the fixed settings.
	outputDirectory   = "PDFs"                                                                       // Folder that receives the PDF files.
	databaseFileName  = "stihl.db"                                                                   // SQLite file that holds the product data.
	apiBaseAddress    = "https://252092-stihl-b2camer.adobeioruntime.net/apis/us-b2c/productmanuals" // Common prefix of both endpoints.
	searchCharacters  = "abcdefghijklmnopqrstuvwxyz0123456789 -."                                    // Characters used to build search terms.
	requestsPerSecond = 5                                                                            // Maximum requests per second.
	maximumAttempts   = 5                                                                            // Number of tries for each request.
) // End of the constants.

type productSuggestion struct { // One product returned by the suggestions API.
	MaterialNumber string `json:"materialNumber"` // Unique product identifier.
	ProductName    string `json:"productName"`    // Human readable product name.
} // End of productSuggestion.

type suggestionsResponse struct { // Body returned by the suggestions API.
	ProductManualsSuggests []productSuggestion `json:"productManualsSuggests"` // Matching products.
} // End of suggestionsResponse.

type productManual struct { // Metadata for one manual.
	DocumentDescription  string `json:"documentDescription"`  // Manual description.
	DocumentIdentifier   string `json:"documentId"`           // Unique document identifier.
	DocumentVersion      string `json:"documentVersion"`      // Document version.
	InformationProductID string `json:"informationProductId"` // Information product identifier.
	PDFSize              string `json:"pdfSize"`              // PDF size in bytes.
	PDFURL               string `json:"pdfUrl"`               // Direct download address.
	PublicationDate      string `json:"publicationDate"`      // Publication date.
	PublicationLanguages string `json:"publicationLanguages"` // Publication language.
	ThumbnailURL         string `json:"thumbnailUrl"`         // Thumbnail address, if any.
} // End of productManual.

type documentsResponse struct { // Body returned by the documents API.
	MaterialNumber string          `json:"materialNumber"` // Product that was requested.
	ProductManuals []productManual `json:"productManuals"` // Manuals for that product.
} // End of documentsResponse.

type application struct { // Shared state of the program.
	httpClient       *http.Client // Client used for every request.
	rateLimiter      *time.Ticker // Spaces out the requests.
	database         *sql.DB      // SQLite database with the product data.
	failedOperations int          // Number of operations that failed.
} // End of application.

const databaseSchema = ` -- Statements that create the tables.
CREATE TABLE products (material_number TEXT PRIMARY KEY, product_name TEXT NOT NULL); -- Discovered products.
CREATE TABLE manuals ( -- One row for each manual of a product.
	material_number TEXT NOT NULL, -- Owning product.
	document_id TEXT, -- Document identifier.
	document_description TEXT, -- Manual description.
	document_version TEXT, -- Document version.
	information_product_id TEXT, -- Information product identifier.
	pdf_size TEXT, -- Size in bytes.
	pdf_url TEXT, -- Download address.
	publication_date TEXT, -- Publication date.
	publication_languages TEXT, -- Publication language.
	thumbnail_url TEXT -- Thumbnail address.
); -- End of the manuals table.
` // End of the schema.

func openDatabase() (*sql.DB, error) { // Delete the old database and create a fresh one.
	for _, oldFile := range []string{databaseFileName, databaseFileName + "-journal"} { // Old database and any leftover journal.
		removeError := os.Remove(oldFile)                                  // Delete the file.
		if removeError != nil && !errors.Is(removeError, os.ErrNotExist) { // A missing file is fine.
			return nil, removeError // Stop rather than reuse old data.
		} // End of the removal check.
		if removeError == nil { // A file was deleted.
			slog.Debug("deleted old database file", "file", oldFile) // Log it.
		} // End of the deletion log check.
	} // End of the removal loop.
	database, openError := sql.Open("sqlite", databaseFileName) // Prepare the connection.
	if openError != nil {                                       // Check for failure.
		return nil, openError // Report it.
	} // End of the open check.
	if _, schemaError := database.Exec(databaseSchema); schemaError != nil { // Create the tables.
		database.Close()        // Release the database.
		return nil, schemaError // Report the failure.
	} // End of the schema check.
	return database, nil // Return the ready database.
} // End of openDatabase.

func (program *application) sendRequest(applicationContext context.Context, requestAddress string) (*http.Response, error) { // GET with throttling and retries.
	var lastError error                                                         // Remember the latest failure.
	for attemptNumber := 1; attemptNumber <= maximumAttempts; attemptNumber++ { // Try several times.
		select { // Wait for permission to send.
		case <-applicationContext.Done(): // The user stopped the program.
			return nil, applicationContext.Err() // Stop immediately.
		case <-program.rateLimiter.C: // The next request slot arrived.
		} // End of the wait.
		slog.Debug("sending request", "url", requestAddress, "attempt", attemptNumber)                             // Log the request.
		request, buildError := http.NewRequestWithContext(applicationContext, http.MethodGet, requestAddress, nil) // Build the request.
		if buildError != nil {                                                                                     // Check for an invalid address.
			return nil, buildError // Retrying cannot help.
		} // End of the build check.
		request.Header.Set("User-Agent", "stihl-manual-downloader/1.0") // Identify the program.
		response, requestError := program.httpClient.Do(request)        // Send the request.
		if requestError == nil {                                        // A response arrived.
			slog.Debug("received response", "url", requestAddress, "status", response.StatusCode) // Log the status.
			if response.StatusCode == http.StatusOK {                                             // The request succeeded.
				return response, nil // Hand the response to the caller.
			} // End of the success check.
			response.Body.Close()                                                               // Discard the failed response.
			lastError = fmt.Errorf("unexpected status %s", response.Status)                     // Record the status.
			if response.StatusCode != http.StatusTooManyRequests && response.StatusCode < 500 { // Permanent failure.
				return nil, lastError // Do not retry.
			} // End of the permanent check.
		} else { // No response arrived.
			lastError = requestError // Record the network failure.
		} // End of the response check.
		if attemptNumber == maximumAttempts { // No tries remain.
			break // Leave the loop without waiting.
		} // End of the final attempt check.
		retryDelay := time.Duration(1<<attemptNumber) * time.Second                                           // Double the delay each time.
		slog.Warn("request failed, retrying", "url", requestAddress, "delay", retryDelay, "error", lastError) // Log the retry.
		select {                                                                                              // Wait before retrying.
		case <-applicationContext.Done(): // The user stopped the program.
			return nil, applicationContext.Err() // Stop immediately.
		case <-time.After(retryDelay): // The delay finished.
		} // End of the delay.
	} // End of the attempt loop.
	return nil, lastError // Report the final failure.
} // End of sendRequest.

func (program *application) fetchJSON(applicationContext context.Context, requestAddress string, destination any) error { // Fetch and decode a response.
	response, requestError := program.sendRequest(applicationContext, requestAddress) // Call the API.
	if requestError != nil {                                                          // Check for failure.
		return requestError // Report it.
	} // End of the request check.
	defer response.Body.Close()                               // Close the body when done.
	return json.NewDecoder(response.Body).Decode(destination) // Decode the body.
} // End of fetchJSON.

func (program *application) recordFailure(message string, key string, failure error) { // Log and count a failure.
	if errors.Is(failure, context.Canceled) { // Stopping is not a failure.
		return // Ignore it.
	} // End of the cancel check.
	slog.Error(message, "key", key, "error", failure) // Log the failure.
	program.failedOperations++                        // Count the failure.
} // End of recordFailure.

func (program *application) searchProducts(applicationContext context.Context, searchTerm string) int { // Run one search and handle new products.
	var response suggestionsResponse                                                                       // Hold the result.
	requestAddress := apiBaseAddress + "/suggests?productName=" + url.QueryEscape(searchTerm)              // Build the address.
	if fetchError := program.fetchJSON(applicationContext, requestAddress, &response); fetchError != nil { // Fetch it.
		program.recordFailure("search failed", searchTerm, fetchError) // Record the failure.
		return 0                                                       // No results.
	} // End of the fetch check.
	for _, suggestion := range response.ProductManualsSuggests { // Visit every product.
		if suggestion.MaterialNumber == "" { // Skip unusable entries.
			continue // Move to the next one.
		} // End of the empty check.
		result, insertError := program.database.Exec("INSERT OR IGNORE INTO products (material_number, product_name) VALUES (?, ?)", suggestion.MaterialNumber, suggestion.ProductName) // Save new products only.
		if insertError != nil {                                                                                                                                                         // Check for failure.
			program.recordFailure("could not save product", suggestion.MaterialNumber, insertError) // Record the failure.
			continue                                                                                // Move to the next one.
		} // End of the insert check.
		if addedRows, countError := result.RowsAffected(); countError == nil && addedRows > 0 { // This product is new.
			slog.Info("discovered product", "materialNumber", suggestion.MaterialNumber, "productName", suggestion.ProductName, "searchTerm", searchTerm) // Log it.
			program.processProduct(applicationContext, suggestion.MaterialNumber)                                                                         // Download its manuals now.
		} // End of the new product check.
	} // End of the product loop.
	return len(response.ProductManualsSuggests) // Return the number of matches.
} // End of searchProducts.

func (program *application) discoverProducts(applicationContext context.Context) { // Try every three character term.
	characters := searchCharacters                                                           // Characters to combine.
	upperCount := program.searchProducts(applicationContext, "MSA")                          // Probe with upper case.
	lowerCount := program.searchProducts(applicationContext, "msa")                          // Probe with lower case.
	slog.Info("case probe finished", "upperResults", upperCount, "lowerResults", lowerCount) // Log the finding.
	if upperCount != lowerCount {                                                            // Case appears to matter.
		characters += strings.ToUpper("abcdefghijklmnopqrstuvwxyz") // Add upper case letters.
	} // End of the case check.
	completedSearches := 0                      // Number of terms searched.
	for _, firstCharacter := range characters { // Choose the first character.
		for _, secondCharacter := range characters { // Choose the second character.
			for _, thirdCharacter := range characters { // Choose the third character.
				if applicationContext.Err() != nil { // The user stopped the program.
					return // Stop searching.
				} // End of the stop check.
				searchTerm := string([]rune{firstCharacter, secondCharacter, thirdCharacter}) // Join the characters.
				if strings.TrimSpace(searchTerm) != searchTerm {                              // The server may trim these.
					continue // Skip the term.
				} // End of the space check.
				program.searchProducts(applicationContext, searchTerm) // Run the search.
				completedSearches++                                    // Count it.
				if completedSearches%500 == 0 {                        // Report progress regularly.
					slog.Info("search progress", "completed", completedSearches) // Log progress.
				} // End of the progress check.
			} // End of the third loop.
		} // End of the second loop.
	} // End of the first loop.
} // End of discoverProducts.

func (program *application) downloadPDF(applicationContext context.Context, pdfAddress string) error { // Download one PDF.
	parsedAddress, parseError := url.Parse(pdfAddress) // Parse the address, decoding %2F.
	if parseError != nil {                             // Check for failure.
		return parseError // Report it.
	} // End of the parse check.
	fileName := filepath.Base(path.Base(parsedAddress.Path))   // Keep only the final file name.
	if !strings.HasSuffix(strings.ToLower(fileName), ".pdf") { // Require a PDF name.
		return fmt.Errorf("not a PDF file name: %q", fileName) // Reject other files.
	} // End of the name check.
	destinationPath := filepath.Join(outputDirectory, fileName)                                                 // Build the target path.
	if fileInformation, statError := os.Stat(destinationPath); statError == nil && fileInformation.Size() > 0 { // Already downloaded.
		slog.Debug("skipping existing file", "file", destinationPath) // Log the skip.
		return nil                                                    // Nothing to do.
	} // End of the existence check.
	response, requestError := program.sendRequest(applicationContext, pdfAddress) // Request the file.
	if requestError != nil {                                                      // Check for failure.
		return requestError // Report it.
	} // End of the request check.
	defer response.Body.Close()                                       // Close the body when done.
	bufferedBody := bufio.NewReader(response.Body)                    // Allow looking ahead.
	signature, peekError := bufferedBody.Peek(5)                      // Read the first bytes.
	if peekError != nil || !bytes.Equal(signature, []byte("%PDF-")) { // Reject error pages.
		return errors.New("response is not a PDF") // Report it.
	} // End of the signature check.
	temporaryPath := destinationPath + ".part"             // Write to a temporary name first.
	temporaryFile, createError := os.Create(temporaryPath) // Create the file.
	if createError != nil {                                // Check for failure.
		return createError // Report it.
	} // End of the create check.
	defer os.Remove(temporaryPath)                                                 // Remove leftovers after a failure.
	writtenBytes, copyError := io.Copy(temporaryFile, bufferedBody)                // Stream the data to disk.
	closeError := temporaryFile.Close()                                            // Flush and close the file.
	if combinedError := errors.Join(copyError, closeError); combinedError != nil { // Check both steps.
		return combinedError // Report the failure.
	} // End of the write check.
	if renameError := os.Rename(temporaryPath, destinationPath); renameError != nil { // Publish the complete file.
		return renameError // Report the failure.
	} // End of the rename check.
	slog.Info("downloaded PDF", "file", destinationPath, "bytes", writtenBytes) // Log success.
	return nil                                                                  // Report success.
} // End of downloadPDF.

func (program *application) processProduct(applicationContext context.Context, materialNumber string) { // Fetch manuals and download them.
	var response documentsResponse                                                                         // Hold the result.
	requestAddress := apiBaseAddress + "/document?materialNumber=" + url.QueryEscape(materialNumber)       // Build the address.
	if fetchError := program.fetchJSON(applicationContext, requestAddress, &response); fetchError != nil { // Fetch it.
		program.recordFailure("document request failed", materialNumber, fetchError) // Record the failure.
		return                                                                       // Skip this product.
	} // End of the fetch check.
	if len(response.ProductManuals) == 0 { // The product has no manuals.
		slog.Debug("no manuals available", "materialNumber", materialNumber) // Log it.
	} // End of the empty check.
	for _, manual := range response.ProductManuals { // Visit every version and language.
		_, insertError := program.database.Exec("INSERT INTO manuals (material_number, document_id, document_description, document_version, information_product_id, pdf_size, pdf_url, publication_date, publication_languages, thumbnail_url) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", materialNumber, manual.DocumentIdentifier, manual.DocumentDescription, manual.DocumentVersion, manual.InformationProductID, manual.PDFSize, manual.PDFURL, manual.PublicationDate, manual.PublicationLanguages, manual.ThumbnailURL) // Save the manual.
		if insertError != nil {                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             // Check for failure.
			program.recordFailure("could not save manual", materialNumber, insertError) // Record the failure.
		} // End of the insert check.
		if manual.PDFURL == "" { // No download is offered.
			continue // Move to the next manual.
		} // End of the address check.
		if downloadError := program.downloadPDF(applicationContext, manual.PDFURL); downloadError != nil { // Download it.
			program.recordFailure("download failed", manual.PDFURL, downloadError) // Record the failure.
		} // End of the download check.
	} // End of the manual loop.
} // End of processProduct.

func run() error { // Set up and execute the program.
	if directoryError := os.MkdirAll(outputDirectory, 0o755); directoryError != nil { // Create the PDF folder.
		return directoryError // Report the failure.
	} // End of the create check.
	database, databaseError := openDatabase() // Create a fresh database.
	if databaseError != nil {                 // Check for failure.
		return databaseError // Report it.
	} // End of the check.
	defer database.Close()                                                                      // Close it on exit.
	applicationContext, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt) // Cancel on Ctrl+C.
	defer stopSignals()                                                                         // Release the signal handler.
	program := &application{                                                                    // Assemble the shared state.
		httpClient:  &http.Client{Timeout: 10 * time.Minute},         // Allow large downloads.
		rateLimiter: time.NewTicker(time.Second / requestsPerSecond), // Create the throttle.
		database:    database,                                        // Attach the database.
	} // End of the state.
	defer program.rateLimiter.Stop()                                                                            // Stop the ticker on exit.
	program.discoverProducts(applicationContext)                                                                // Find products and download manuals.
	slog.Info("finished", "failures", program.failedOperations, "interrupted", applicationContext.Err() != nil) // Summarise.
	return nil                                                                                                  // Report success.
} // End of run.

func main() { // Program entry point.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))) // Log debug to console.
	if runError := run(); runError != nil {                                                                 // Execute the program.
		slog.Error("program failed", "error", runError) // Log the failure.
		os.Exit(1)                                      // Exit with an error code.
	} // End of the failure check.
} // End of main.
