// Program main discovers STIHL products and downloads every product manual PDF.
package main // Declare the executable package.

import ( // Import the standard library packages.
	"bufio"         // Read the cache files line by line.
	"bytes"         // Check the PDF file signature.
	"context"       // Cancel work when the user stops the program.
	"encoding/json" // Decode API responses and encode output files.
	"errors"        // Create and inspect error values.
	"flag"          // Read command line settings.
	"fmt"           // Format text and errors.
	"io"            // Copy response data.
	"log/slog"      // Write structured log messages.
	"net/http"      // Send HTTP requests.
	"net/url"       // Escape and parse web addresses.
	"os"            // Work with files and process signals.
	"os/signal"     // Listen for the interrupt signal.
	"path"          // Extract file names from URL paths.
	"path/filepath" // Build operating system file paths.
	"sort"          // Sort the output for stable results.
	"strings"       // Manipulate text.
	"sync"          // Coordinate goroutines.
	"time"          // Control delays and timeouts.
) // End of the import list.

const ( // Define the fixed settings.
	outputDirectory       = "PDFs"          // Folder that receives the PDF files.
	cacheDirectory        = "cache"         // Folder that stores API responses between runs.
	productsFileName      = "products.json" // File that receives the collected product data.
	maximumAttempts       = 5               // Number of tries for each request.
	maximumTermLength     = 8               // Longest search term used when results are capped.
	minimumResultCap      = 5               // Smallest result count that can be treated as a cap.
	minimumCappedSearches = 2               // Number of searches at the maximum that indicates a cap.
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

type productRecord struct { // One entry in the final output file.
	MaterialNumber string          `json:"materialNumber"` // Unique product identifier.
	ProductName    string          `json:"productName"`    // Human readable product name.
	ProductManuals []productManual `json:"productManuals"` // All manuals for the product.
} // End of productRecord.

type cacheEntry struct { // One line in a cache file.
	Key   string          `json:"key"`   // Search term or material number.
	Value json.RawMessage `json:"value"` // Raw API response.
} // End of cacheEntry.

type responseCache struct { // Thread safe cache stored on disk.
	mutex   sync.Mutex                 // Protects the map and the file.
	entries map[string]json.RawMessage // Responses held in memory.
	file    *os.File                   // Open file that receives new entries.
} // End of responseCache.

type application struct { // Shared state of the program.
	httpClient       *http.Client              // Client used for every request.
	rateLimiter      *time.Ticker              // Spaces out the requests.
	apiBaseAddress   string                    // Common prefix of both endpoints.
	refreshCache     bool                      // Ignore cached responses when true.
	searchCache      *responseCache            // Cached suggestion responses (also tracks tested terms).
	documentCache    *responseCache            // Cached document responses.
	productMutex     sync.Mutex                // Protects the product map and failure counter.
	products         map[string]*productRecord // Products keyed by material number.
	productQueue     chan string               // Material numbers waiting for download.
	failedOperations int                       // Number of operations that failed.
} // End of application.

func openResponseCache(cacheFilePath string) (*responseCache, error) { // Load a cache file and open it for appending.
	cache := &responseCache{entries: map[string]json.RawMessage{}}                          // Start with an empty cache.
	file, openError := os.OpenFile(cacheFilePath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644) // Open or create the file.
	if openError != nil {                                                                   // Check whether opening failed.
		return nil, openError // Report the failure.
	} // End of the open check.
	scanner := bufio.NewScanner(file)                   // Create a line reader.
	scanner.Buffer(make([]byte, 64*1024), 32*1024*1024) // Allow very long lines.
	for scanner.Scan() {                                // Visit every line.
		var entry cacheEntry                                                   // Hold the decoded line.
		if json.Unmarshal(scanner.Bytes(), &entry) == nil && entry.Key != "" { // Skip blank or half written lines.
			cache.entries[entry.Key] = entry.Value // Remember the response.
		} // End of the decode check.
	} // End of the line loop.
	if scanError := scanner.Err(); scanError != nil { // Check for a reading failure.
		file.Close()          // Release the file.
		return nil, scanError // Report the failure.
	} // End of the scan check.
	if _, writeError := file.WriteString("\n"); writeError != nil { // Separate new entries from any half written line.
		file.Close()           // Release the file.
		return nil, writeError // Report the failure.
	} // End of the write check.
	cache.file = file // Keep the file for appending.
	return cache, nil // Return the ready cache.
} // End of openResponseCache.

func (cache *responseCache) load(key string) (json.RawMessage, bool) { // Look up a cached response.
	cache.mutex.Lock()                 // Lock the cache.
	defer cache.mutex.Unlock()         // Unlock when done.
	value, found := cache.entries[key] // Read the entry.
	return value, found                // Return the result.
} // End of load.

func (cache *responseCache) store(key string, value json.RawMessage) { // Save a response.
	cache.mutex.Lock()                                                            // Lock the cache.
	defer cache.mutex.Unlock()                                                    // Unlock when done.
	cache.entries[key] = value                                                    // Keep it in memory.
	encodedEntry, encodeError := json.Marshal(cacheEntry{Key: key, Value: value}) // Encode one line.
	if encodeError == nil {                                                       // Write only valid data.
		_, encodeError = cache.file.Write(append(encodedEntry, '\n')) // Append the line to disk.
	} // End of the write step.
	if encodeError != nil { // Check for a failure.
		slog.Warn("could not save cache entry", "key", key, "error", encodeError) // Log the problem.
	} // End of the failure check.
} // End of store.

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

func (program *application) fetchJSON(applicationContext context.Context, cache *responseCache, key, requestAddress string, destination any) error { // Fetch and decode a response.
	if cachedValue, found := cache.load(key); found && !program.refreshCache { // Use the cache when allowed.
		slog.Debug("using cached response", "key", key) // Log the cache hit.
		return json.Unmarshal(cachedValue, destination) // Decode the cached data.
	} // End of the cache check.
	response, requestError := program.sendRequest(applicationContext, requestAddress) // Call the API.
	if requestError != nil {                                                          // Check for failure.
		return requestError // Report it.
	} // End of the request check.
	defer response.Body.Close()                          // Close the body when done.
	responseBody, readError := io.ReadAll(response.Body) // Read the whole body.
	if readError != nil {                                // Check for failure.
		return readError // Report it.
	} // End of the read check.
	if decodeError := json.Unmarshal(responseBody, destination); decodeError != nil { // Decode the body.
		return fmt.Errorf("invalid JSON: %w", decodeError) // Report bad data.
	} // End of the decode check.
	cache.store(key, responseBody) // Cache only valid responses.
	return nil                     // Report success.
} // End of fetchJSON.

func (program *application) recordFailure(message string, key string, failure error) { // Log and count a failure.
	if errors.Is(failure, context.Canceled) { // Stopping is not a failure.
		return // Ignore it.
	} // End of the cancel check.
	slog.Error(message, "key", key, "error", failure) // Log the failure.
	program.productMutex.Lock()                       // Lock the counter.
	program.failedOperations++                        // Count the failure.
	program.productMutex.Unlock()                     // Unlock the counter.
} // End of recordFailure.

func (program *application) searchProducts(applicationContext context.Context, searchTerm string) []productSuggestion { // Run one search.
	var response suggestionsResponse                                                                                                        // Hold the result.
	requestAddress := program.apiBaseAddress + "/suggests?productName=" + url.QueryEscape(searchTerm)                                       // Build the address.
	if fetchError := program.fetchJSON(applicationContext, program.searchCache, searchTerm, requestAddress, &response); fetchError != nil { // Fetch it.
		program.recordFailure("search failed", searchTerm, fetchError) // Record the failure.
		return nil                                                     // Return no products.
	} // End of the fetch check.
	for _, suggestion := range response.ProductManualsSuggests { // Visit every product.
		if suggestion.MaterialNumber == "" { // Skip unusable entries.
			continue // Move to the next one.
		} // End of the empty check.
		program.productMutex.Lock()                                    // Lock the product map.
		_, alreadyKnown := program.products[suggestion.MaterialNumber] // Check for a duplicate.
		if !alreadyKnown {                                             // This product is new.
			program.products[suggestion.MaterialNumber] = &productRecord{MaterialNumber: suggestion.MaterialNumber, ProductName: suggestion.ProductName, ProductManuals: []productManual{}} // Store it.
		} // End of the new product check.
		program.productMutex.Unlock() // Unlock the product map.
		if !alreadyKnown {            // Queue each product only once.
			slog.Info("discovered product", "materialNumber", suggestion.MaterialNumber, "productName", suggestion.ProductName, "searchTerm", searchTerm) // Log it.
			select {                                                                                                                                      // Queue without blocking after a stop.
			case program.productQueue <- suggestion.MaterialNumber: // Send to the downloader.
			case <-applicationContext.Done(): // The program is stopping.
			} // End of the queue step.
		} // End of the queue check.
	} // End of the product loop.
	return response.ProductManualsSuggests // Return the matches.
} // End of searchProducts.

func (program *application) runSearches(applicationContext context.Context, searchTerms []string, workerCount int) map[string]int { // Search many terms in parallel.
	resultCounts := map[string]int{}                                    // Number of results for each term.
	var resultMutex sync.Mutex                                          // Protects the result map.
	var waitGroup sync.WaitGroup                                        // Tracks the workers.
	termQueue := make(chan string)                                      // Delivers terms to workers.
	for workerNumber := 0; workerNumber < workerCount; workerNumber++ { // Start the workers.
		waitGroup.Add(1) // Count this worker.
		go func() {      // Run in the background.
			defer waitGroup.Done()              // Mark the worker finished.
			for searchTerm := range termQueue { // Take terms until the queue closes.
				suggestions := program.searchProducts(applicationContext, searchTerm) // Run the search.
				resultMutex.Lock()                                                    // Lock the counts.
				resultCounts[searchTerm] = len(suggestions)                           // Save the count.
				resultMutex.Unlock()                                                  // Unlock the counts.
			} // End of the term loop.
		}() // Launch the worker.
	} // End of the worker startup.
	for termNumber, searchTerm := range searchTerms { // Feed every term.
		if applicationContext.Err() != nil { // The user stopped the program.
			break // Stop feeding.
		} // End of the stop check.
		if termNumber%500 == 0 { // Report progress regularly.
			slog.Info("search progress", "completed", termNumber, "total", len(searchTerms)) // Log progress.
		} // End of the progress check.
		termQueue <- searchTerm // Hand the term to a worker.
	} // End of the feed loop.
	close(termQueue)    // Tell workers no more terms are coming.
	waitGroup.Wait()    // Wait for all workers.
	return resultCounts // Return the counts.
} // End of runSearches.

func generateSearchTerms(characters []string) []string { // Build every three character permutation with repetition.
	var searchTerms []string                    // Collect the terms.
	for _, firstCharacter := range characters { // Choose the first character.
		for _, secondCharacter := range characters { // Choose the second character.
			for _, thirdCharacter := range characters { // Choose the third character.
				searchTerm := firstCharacter + secondCharacter + thirdCharacter // Join them.
				if strings.TrimSpace(searchTerm) == searchTerm {                // Skip terms the server may trim.
					searchTerms = append(searchTerms, searchTerm) // Keep the term.
				} // End of the space check.
			} // End of the third loop.
		} // End of the second loop.
	} // End of the first loop.
	return searchTerms // Return all terms.
} // End of generateSearchTerms.

func (program *application) discoverProducts(applicationContext context.Context, characterSet string, workerCount int) { // Find as many products as possible.
	upperSuggestions := program.searchProducts(applicationContext, "MSA") // Probe with upper case.
	lowerSuggestions := program.searchProducts(applicationContext, "msa") // Probe with lower case.
	upperNumbers := map[string]bool{}                                     // Products found in upper case.
	for _, suggestion := range upperSuggestions {                         // Visit upper case results.
		upperNumbers[suggestion.MaterialNumber] = true // Remember each one.
	} // End of the upper loop.
	caseInsensitive := len(upperSuggestions) > 0 && len(upperSuggestions) == len(lowerSuggestions) // Compare the sizes.
	for _, suggestion := range lowerSuggestions {                                                  // Compare the contents.
		caseInsensitive = caseInsensitive && upperNumbers[suggestion.MaterialNumber] // Require the same products.
	} // End of the comparison.
	slog.Info("case probe finished", "caseInsensitive", caseInsensitive, "upperResults", len(upperSuggestions), "lowerResults", len(lowerSuggestions)) // Log the finding.
	if !caseInsensitive && len(upperSuggestions) != len(lowerSuggestions) {                                                                            // Case appears to matter.
		characterSet += strings.ToUpper(characterSet) // Add upper case characters.
	} // End of the case check.
	var characters []string                  // Unique characters to combine.
	seenCharacters := map[rune]bool{}        // Characters already added.
	for _, character := range characterSet { // Visit each character.
		if !seenCharacters[character] { // Avoid duplicates.
			seenCharacters[character] = true                   // Mark it as added.
			characters = append(characters, string(character)) // Keep it.
		} // End of the duplicate check.
	} // End of the character loop.
	searchTerms := generateSearchTerms(characters)                                               // Build the first round.
	testedTerms := map[string]bool{}                                                             // Terms already scheduled.
	resultCap := 0                                                                               // Detected maximum result count, zero if none.
	for termLength := 3; len(searchTerms) > 0 && applicationContext.Err() == nil; termLength++ { // Deepen while needed.
		slog.Info("starting search round", "termLength", termLength, "terms", len(searchTerms)) // Log the round.
		resultCounts := program.runSearches(applicationContext, searchTerms, workerCount)       // Run the round.
		if termLength == 3 {                                                                    // Detect a cap once.
			largestCount, searchesAtLargest := 0, 0    // Track the maximum.
			for _, resultCount := range resultCounts { // Visit every count.
				if resultCount > largestCount { // Found a bigger result.
					largestCount, searchesAtLargest = resultCount, 1 // Restart the tally.
				} else if resultCount == largestCount { // Found another maximum.
					searchesAtLargest++ // Count it.
				} // End of the comparison.
			} // End of the count loop.
			if largestCount >= minimumResultCap && searchesAtLargest >= minimumCappedSearches { // Looks truncated.
				resultCap = largestCount // Remember the cap.
			} // End of the cap check.
			slog.Info("result cap analysis", "largestCount", largestCount, "searchesAtLargest", searchesAtLargest, "assumedCap", resultCap) // Log it.
		} // End of the detection step.
		var longerTerms []string                             // Terms for the next round.
		if resultCap > 0 && termLength < maximumTermLength { // Expansion is useful.
			for _, searchTerm := range searchTerms { // Visit the finished terms.
				if resultCounts[searchTerm] < resultCap { // This result was complete.
					continue // No need to expand.
				} // End of the completeness check.
				for _, character := range characters { // Try every extension.
					if character == " " { // Spaces are added together with a character below.
						continue // Skip a bare space.
					} // End of the space check.
					extensions := []string{searchTerm + character, character + searchTerm} // Extend at both ends.
					if seenCharacters[' '] {                                               // Spaces are allowed.
						extensions = append(extensions, searchTerm+" "+character) // Reach multi word names.
					} // End of the space extension.
					for _, extension := range extensions { // Visit the new terms.
						if !testedTerms[extension] { // Skip repeats.
							testedTerms[extension] = true                // Mark it.
							longerTerms = append(longerTerms, extension) // Schedule it.
						} // End of the repeat check.
					} // End of the extension loop.
				} // End of the character loop.
			} // End of the term loop.
		} // End of the expansion.
		searchTerms = longerTerms // Move to the next round.
	} // End of the round loop.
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
	var response documentsResponse                                                                                                                // Hold the result.
	requestAddress := program.apiBaseAddress + "/document?materialNumber=" + url.QueryEscape(materialNumber)                                      // Build the address.
	if fetchError := program.fetchJSON(applicationContext, program.documentCache, materialNumber, requestAddress, &response); fetchError != nil { // Fetch it.
		program.recordFailure("document request failed", materialNumber, fetchError) // Record the failure.
		return                                                                       // Skip this product.
	} // End of the fetch check.
	if len(response.ProductManuals) == 0 { // The product has no manuals.
		slog.Debug("no manuals available", "materialNumber", materialNumber) // Log it.
		return                                                               // Nothing to download.
	} // End of the empty check.
	program.productMutex.Lock()                                               // Lock the product map.
	program.products[materialNumber].ProductManuals = response.ProductManuals // Keep every version and language.
	program.productMutex.Unlock()                                             // Unlock the product map.
	for _, manual := range response.ProductManuals {                          // Visit every manual.
		if applicationContext.Err() != nil { // The user stopped the program.
			return // Stop downloading.
		} // End of the stop check.
		if manual.PDFURL == "" { // No download is offered.
			continue // Move to the next manual.
		} // End of the address check.
		if downloadError := program.downloadPDF(applicationContext, manual.PDFURL); downloadError != nil { // Download it.
			program.recordFailure("download failed", manual.PDFURL, downloadError) // Record the failure.
		} // End of the download check.
	} // End of the manual loop.
} // End of processProduct.

func (program *application) saveProducts() error { // Write the collected data.
	program.productMutex.Lock()                                 // Lock the product map.
	defer program.productMutex.Unlock()                         // Unlock when done.
	records := make([]*productRecord, 0, len(program.products)) // Prepare a list.
	for _, record := range program.products {                   // Visit every product.
		records = append(records, record) // Add it.
	} // End of the product loop.
	sort.Slice(records, func(firstIndex, secondIndex int) bool { // Order the list.
		return records[firstIndex].MaterialNumber < records[secondIndex].MaterialNumber // Compare identifiers.
	}) // End of the sort.
	encodedData, encodeError := json.MarshalIndent(records, "", "  ") // Encode readable JSON.
	if encodeError != nil {                                           // Check for failure.
		return encodeError // Report it.
	} // End of the encode check.
	slog.Info("saving product data", "file", productsFileName, "products", len(records)) // Log the save.
	return os.WriteFile(productsFileName, encodedData, 0o644)                            // Write the file.
} // End of saveProducts.

func run() error { // Set up and execute the program.
	characterSet := flag.String("characters", "abcdefghijklmnopqrstuvwxyz0123456789 -.", "characters used to build search terms")          // Character setting.
	requestsPerSecond := flag.Int("rate", 5, "maximum requests per second")                                                                // Throttle setting.
	workerCount := flag.Int("workers", 5, "parallel search workers")                                                                       // Concurrency setting.
	refreshCache := flag.Bool("refresh", false, "ignore cached API responses")                                                             // Refresh setting.
	apiBaseAddress := flag.String("api", "https://252092-stihl-b2camer.adobeioruntime.net/apis/us-b2c/productmanuals", "API base address") // Endpoint setting.
	flag.Parse()                                                                                                                           // Read the command line.
	if *requestsPerSecond < 1 || *requestsPerSecond > 100 || *workerCount < 1 {                                                            // Validate the settings.
		return errors.New("rate must be 1-100 and workers at least 1") // Explain the limits.
	} // End of the validation.
	for _, directory := range []string{outputDirectory, cacheDirectory} { // Visit required folders.
		if directoryError := os.MkdirAll(directory, 0o755); directoryError != nil { // Create the folder.
			return directoryError // Report the failure.
		} // End of the create check.
	} // End of the folder loop.
	searchCache, searchCacheError := openResponseCache(filepath.Join(cacheDirectory, "searches.jsonl")) // Open the search cache.
	if searchCacheError != nil {                                                                        // Check for failure.
		return searchCacheError // Report it.
	} // End of the check.
	defer searchCache.file.Close()                                                                           // Close it on exit.
	documentCache, documentCacheError := openResponseCache(filepath.Join(cacheDirectory, "documents.jsonl")) // Open the document cache.
	if documentCacheError != nil {                                                                           // Check for failure.
		return documentCacheError // Report it.
	} // End of the check.
	defer documentCache.file.Close()                                                            // Close it on exit.
	applicationContext, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt) // Cancel on Ctrl+C.
	defer stopSignals()                                                                         // Release the signal handler.
	program := &application{                                                                    // Assemble the shared state.
		httpClient:     &http.Client{Timeout: 10 * time.Minute},                         // Allow large downloads.
		rateLimiter:    time.NewTicker(time.Second / time.Duration(*requestsPerSecond)), // Create the throttle.
		apiBaseAddress: strings.TrimRight(*apiBaseAddress, "/"),                         // Normalise the address.
		refreshCache:   *refreshCache,                                                   // Apply the refresh setting.
		searchCache:    searchCache,                                                     // Attach the search cache.
		documentCache:  documentCache,                                                   // Attach the document cache.
		products:       map[string]*productRecord{},                                     // Start with no products.
		productQueue:   make(chan string, 100000),                                       // Let searching run ahead.
	} // End of the state.
	defer program.rateLimiter.Stop()         // Stop the ticker on exit.
	downloadsFinished := make(chan struct{}) // Signals the end of downloading.
	go func() {                              // Download while searching continues.
		defer close(downloadsFinished)                     // Announce completion.
		for materialNumber := range program.productQueue { // Take each discovered product.
			if applicationContext.Err() == nil { // Keep working unless stopped.
				program.processProduct(applicationContext, materialNumber) // Handle the product.
			} // End of the stop check.
		} // End of the queue loop.
	}() // Launch the downloader.
	program.discoverProducts(applicationContext, strings.ToLower(*characterSet), *workerCount) // Find products.
	close(program.productQueue)                                                                // No more products will arrive.
	<-downloadsFinished                                                                        // Wait for the downloads.
	if saveError := program.saveProducts(); saveError != nil {                                 // Write the output file.
		return saveError // Report the failure.
	} // End of the save check.
	slog.Info("finished", "products", len(program.products), "failures", program.failedOperations, "interrupted", applicationContext.Err() != nil) // Summarise.
	return nil                                                                                                                                     // Report success.
} // End of run.

func main() { // Program entry point.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))) // Log debug to console.
	if runError := run(); runError != nil {                                                                 // Execute the program.
		slog.Error("program failed", "error", runError) // Log the failure.
		os.Exit(1)                                      // Exit with an error code.
	} // End of the failure check.
} // End of main.
