# 🌳 STIHL Manuals Library 🪚

**Welcome!** 👋 Whether you're starting your first chainsaw, looking after a community garden, teaching a trade, or just trying to find the booklet you lost years ago, this collection is here to help.

## 🧭 Contents

- [What's inside](#-whats-inside)
- [Quick start](#-quick-start)
- [Guide for every reader](#-guide-for-every-reader)
- [How to read a manual](#-how-to-read-a-manual)
- [Get more life from your equipment](#-get-more-life-from-your-equipment)
- [Community project ideas](#-community-project-ideas)
- [Frequently asked questions](#-frequently-asked-questions)
- [Manual index](#-manual-index)

## 👋 You belong here

You don't need to be a mechanic or a programmer. If you can open a PDF, you can use this library. Take what you need, go at your own pace, and feel free to ask for help.

## ⏱️ Quick start

1. 🔎 Find the model name printed on your machine or its packaging.
2. 📑 Look it up in the [manual index](#-manual-index) below.
3. 📥 Open the PDF and download it.
4. 🦺 Read the safety section first.
5. 🔖 Bookmark the maintenance and troubleshooting pages.

## 📦 What's inside

|              |                                                                                        |
| ------------ | -------------------------------------------------------------------------------------- |
| 📄 Manuals   | **468 PDFs**                                                                           |
| 📚 Pages     | About **37,400**                                                                       |
| 💾 Size      | About **1.5 GB**                                                                       |
| 🌍 Languages | Mostly English and Spanish; some include French or other languages                     |
| 🔗 Source    | [STIHL USA owner's manuals](https://www.stihlusa.com/en/support-events/owners-manuals) |

The collection covers chainsaws, trimmers, blowers, hedge trimmers, pole pruners, edgers, cut-off machines, mowers, pressure washers, batteries, chargers, accessories and more.

These are mainly **instruction (owner's) manuals**. Depending on the product, they can include:

- 🦺 Safety precautions and warnings
- 🔩 Diagrams naming the main parts
- 🛠️ Assembly, operation and user maintenance
- ❓ Troubleshooting
- 📐 Specifications
- 🧊 Storage advice

> ℹ️ This is **not** a set of workshop repair manuals or exploded parts catalogs. For internal repairs and replacement part numbers, ask an authorized STIHL dealer.

## 👥 Guide for every reader

### 🏡 Homeowners and gardeners

Read your manual before the busy season. Note which fuel, oil, battery or accessory your model calls for, and check it before you buy supplies.

### 🆕 First-time users

Start with the safety precautions and the diagram of main parts. Learn how to stop the machine before you start it. Ask a dealer or experienced trainer to show you in person.

### 🧑‍🌾 Landscapers, farmers and crews

Keep the manuals for your fleet on a phone or shared drive, so they're available on site. Use them to write pre-work checks and to brief new team members.

### 🧑‍🏫 Teachers and students

Compare two manuals and discuss how the warnings, diagrams and steps differ. Students can practice finding specifications and explaining a procedure in plain words.

### 🔧 Repair volunteers

Use the manual to confirm normal operation and user-level maintenance. Refer internal repairs to a qualified technician.

### 🛒 Buyers of used equipment

Before buying, read the manual to learn which parts, guards and controls should be present. Then inspect the machine against it.

### 💻 Developers and archivists

`main.go` shows one way to discover, record and download documents, with rate limiting, retries and resume support. Please keep requests considerate.

## 📖 How to read a manual

| Look for                 | Ask yourself                                               |
| ------------------------ | ---------------------------------------------------------- |
| 🦺 Safety                | What protective equipment do I need? What must I never do? |
| 🔩 Main parts            | Can I find each control and guard on my machine?           |
| ▶️ Starting and stopping | How do I shut it off quickly?                              |
| ⛽ Fuel or 🔋 battery    | What does this model require?                              |
| 🧰 Maintenance           | What is due before use, and what is due later?             |
| ❓ Troubleshooting       | What can I safely check myself?                            |
| 📐 Specifications        | Does this tool suit the job?                               |
| 🧊 Storage               | How should I put it away for the off-season?               |

## 🔧 Get more life from your equipment

- 📅 Keep a simple log of the date, model, work done and problems noticed.
- 🧼 Clean your equipment the way its manual describes.
- 👀 Inspect guards, handles and fasteners as often as the manual says.
- 🛑 Stop using a machine that is damaged, and have it checked.
- 🧾 Keep your receipt and serial number for warranty and recall questions.

**Sample log** you can copy:

| Date | Model | What I checked or did | Next step |
| ---- | ----- | --------------------- | --------- |
|      |       |                       |           |

## 🤲 Community project ideas

1. **Neighborhood safety hour:** review one manual together and discuss protective equipment.
2. **Tool library shelf:** add a QR code to each tool that links to its manual.
3. **Volunteer checklist:** turn a manual's pre-use checks into a one-page card, and verify it against the original.
4. **Plain-language workshop:** help neighbors find and understand the sections they need.
5. **Classroom research:** study how technical documents use pictures to cross language barriers.

## ❓ Frequently asked questions

**Is it free to use?** The repository is free to browse and download. STIHL's rights in its manuals still apply.

**Do I need to install anything?** No. A PDF reader is enough. Python and Go are only for searching or updating.

**Which language will I get?** It varies by file. Many include English and Spanish.

**My model isn't listed. What now?** Try a related series name, run the search script, or use the official STIHL page.

**Is every manual the latest version?** Not necessarily. Check with STIHL before relying on an older copy.

**Where are parts lists and workshop manuals?** STIHL says these are available only to authorized servicing dealers, not the general public.

## 🚀 How to get the manuals

**📥 One manual:** open the [`PDFs`](PDFs) folder, click a file, then use the download button.

**🗜️ Everything:** click **Code → Download ZIP** at the top of the repository page.

**💻 With Git:**

```bash
git clone --depth 1 https://github.com/PrajwalKoirala638/stihlusa-com-documentation.git
```

## 🔍 Find your model

Files are named by document number (for example `0458-156-8621-A_ZBA_01_00.pdf`), not by model. Check the model name printed on your machine, then search the first two pages of each PDF.

After downloading the collection, install Python and PyMuPDF (`pip install pymupdf`), save this as `find.py` in the repository folder, and run `python find.py "MS 362"`:

```python
import pathlib
import sys

import pymupdf

pymupdf.TOOLS.mupdf_display_errors(False)  # hide harmless PDF warnings

model = " ".join(sys.argv[1].split()).lower()
for path in sorted(pathlib.Path("PDFs").iterdir()):
    with pymupdf.open(path) as document:
        pages = [document[i].get_text() for i in range(min(2, len(document)))]
    if model in " ".join(" ".join(pages).split()).lower():
        print(path)
```

Some manuals cover several models in a shortened form, such as "MSA 120 C, MSA 140 C" or "HS 46, 56". If nothing appears, try just the number or the series letters.

## 💚 How these manuals can help you

- **Stay safer.** Read about protective equipment, kickback, fuel and battery handling before you start.
- **Make equipment last.** Follow the maintenance and storage guidance for your model.
- **Save time and money.** Check the troubleshooting section before you pay for a visit.
- **Waste less.** A well-kept tool needs replacing less often.
- **Buy wisely.** Compare specifications, including used equipment you're considering.
- **Talk to your dealer clearly.** Use the correct names for parts and describe what you've checked.

## 🤝 How they can help your community

- 🏫 **Schools and trade programs** can use them to teach maintenance and technical reading.
- 🌻 **Community gardens and volunteer crews** can build safety briefings and maintenance checklists.
- 🔧 **Repair cafés and tool libraries** can look up how a borrowed or donated machine should be used and cared for.
- 🌪️ **Cleanup groups** can review instructions before storm season. Manuals don't replace hands-on training, especially for chainsaw work.
- 🗣️ **Spanish speakers** can read many of these in their own language.

## 💡 Learning to improve products

Designers, makers and technical writers can study these manuals to improve their own work:

- How are hazards explained and illustrated?
- How is maintenance broken into clear steps and schedules?
- How does one document serve readers in several languages?
- Where might a user get confused, and how could a design or instruction prevent it?

Use them for ideas and learning, and write your own text and artwork. Don't modify a STIHL product in ways the manual or manufacturer doesn't allow, since that can make it dangerous and affect the warranty.

## ⚙️ Update the collection

`main.go` searches STIHL's product manual service and downloads PDFs that aren't already in the folder. You need the Go version listed in `go.mod` or newer.

```bash
go run .
```

- It saves progress in `stihl.db`, so you can stop with `Ctrl+C` and run it again.
- A full run tries 46,656 search terms at up to 5 requests per second, so expect **at least 2.5 hours**.
- Saved searches aren't repeated. To check for new products or revisions, delete `stihl.db` first.

`upload.py` is the maintainer's Git sync tool. **You don't need it to use the manuals.** It can rewrite or delete PDFs and it pushes to Git, so read its header before running it.

## 🧾 Safety Data Sheets, Catalog and Product Safety Manuals

These are official STIHL USA pages. Use them alongside the manuals in this repository.

| Resource                                                                               | What it's for                                                                             |
| -------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| 🧪 [Safety Data Sheets](https://www.stihlusa.com/safety/data-sheets/)                  | Chemical hazards, handling and first aid information for products such as oils and fluids |
| 📖 [Product Catalog](https://www.stihlusa.com/en/discover/online-catalogs)             | The product lineup, for comparing models and accessories                                  |
| 🦺 [Product Safety Manuals](https://www.stihlusa.com/en/support-events/safety/manuals) | Safety guidance by product type, including English and Spanish versions                   |

## ⚠️ Please note

- This is an **unofficial** project. It is not affiliated with or endorsed by STIHL.
- STIHL, its manuals, illustrations and trademarks belong to their owners. The [MIT License](LICENSE) applies to this project's own code, **not to the manuals**.
- Manuals are revised over time. Check the [official STIHL page](https://www.stihlusa.com/en/support-events/owners-manuals) for the current version, and follow the manual that matches your exact model.

## 📇 Manual index

All 468 PDFs, grouped by type. Click a category to open it, then use your browser's search (`Ctrl+F` or `Cmd+F`). Names and groups were generated automatically from each file, so confirm the model on the manual's cover. Repeated names can be different editions. Anything hard to classify is under accessories and other manuals.

<details>
<summary><b>🪚 Chainsaws</b> (74 manuals)</summary>

| Model or title                 | Pages | PDF                                        |
| ------------------------------ | ----: | ------------------------------------------ |
| MS 150 C                       |   132 | [Open](PDFs/0458-560-8621-B_ZBA_09_02.pdf) |
| MS 150 TC                      |   124 | [Open](PDFs/0458-561-8621-B_ZBA_12_02.pdf) |
| MS 151 C                       |   120 | [Open](PDFs/0458-506-8621-B_ZBA_05_01.pdf) |
| MS 151 TC                      |   108 | [Open](PDFs/0458-508-8621-B_ZBA_04_01.pdf) |
| MS 162, 172                    |   108 | [Open](PDFs/0458-200-8621-A_ZBA_03_01.pdf) |
| MS 170, 180                    |   124 | [Open](PDFs/0458-207-8621-A_ZBA_01_00.pdf) |
| MS 170, 180                    |   136 | [Open](PDFs/0458-207-8621-C_ZBA_11_02.pdf) |
| MS 171, 181, 211               |   144 | [Open](PDFs/0458-533-8621-D_ZBA_19_02.pdf) |
| MS 182, 212                    |   112 | [Open](PDFs/0458-221-8621-A_ZBA_03_01.pdf) |
| MS 192                         |   132 | [Open](PDFs/0458-151-8621-B_ZBA_01_00.pdf) |
| MS 192 T                       |   124 | [Open](PDFs/0458-217-8621-C_ZBA_01_00.pdf) |
| MS 193                         |   132 | [Open](PDFs/0458-558-8621-A_ZBA_07_01.PDF) |
| MS 193 T                       |   128 | [Open](PDFs/0458-559-8621-A_ZBA_07_02.pdf) |
| MS 194 C                       |   120 | [Open](PDFs/0458-528-8621-B_ZBA_03_01.pdf) |
| MS 194 T                       |   108 | [Open](PDFs/0458-568-8621-B_ZBA_03_01.pdf) |
| MS 200 T                       |   116 | [Open](PDFs/0458-162-8621_ZBA_01_00.pdf)   |
| MS 201                         |   132 | [Open](PDFs/0458-577-8621-B_ZBA_01_01.pdf) |
| MS 201 C-M                     |   120 | [Open](PDFs/0458-598-8621-C_ZBA_06_01.pdf) |
| MS 201 T                       |   124 | [Open](PDFs/0458-578-8621-B_ZBA_01_01.pdf) |
| MS 201 TC-M                    |   108 | [Open](PDFs/0458-599-8621-C_ZBA_10_01.pdf) |
| MS 210, 230, 250               |   148 | [Open](PDFs/0458-208-8621-A_ZBA_01_00.pdf) |
| MS 241 C-M                     |   132 | [Open](PDFs/0458-738-8621-B_ZBA_06_01.PDF) |
| MS 250                         |   120 | [Open](PDFs/0458-208-8621-D_ZBA_03_01.pdf) |
| MS 251                         |   128 | [Open](PDFs/0458-737-8621-C_ZBA_03_01.pdf) |
| MS 251                         |   136 | [Open](PDFs/0458-737-8621-A_ZBA_01_01.pdf) |
| MS 261                         |   108 | [Open](PDFs/0458-573-8621-E_ZBA_02_01.pdf) |
| MS 261 C-M                     |   124 | [Open](PDFs/0458-153-8621-C_ZBA_03_01.pdf) |
| MS 261 C-MQ                    |   128 | [Open](PDFs/0458-160-8621-A_ZBA_08_01.pdf) |
| MS 261 C-Q                     |   136 | [Open](PDFs/0458-575-8621-B_ZBA_01_01.pdf) |
| MS 271, 291                    |   124 | [Open](PDFs/0458-574-8621-D_ZBA_03_01.pdf) |
| MS 271, 291                    |   136 | [Open](PDFs/0458-574-8621-B_ZBA_01_01.pdf) |
| MS 291 C-Q                     |   132 | [Open](PDFs/0458-576-8621-C_ZBA_01_01.pdf) |
| MS 311, 391                    |   124 | [Open](PDFs/0458-542-8621-D_ZBA_05_01.pdf) |
| MS 311, 391                    |   132 | [Open](PDFs/0458-542-8621-B_ZBA_01_01.pdf) |
| MS 362                         |   124 | [Open](PDFs/0458-553-8621-G_ZBA_03_01.pdf) |
| MS 362                         |   132 | [Open](PDFs/0458-553-8621-D_ZBA_02_01.pdf) |
| MS 362 C-M                     |   124 | [Open](PDFs/0458-154-8621-B_ZBA_05_01.pdf) |
| MS 362 C-M                     |   120 | [Open](PDFs/0458-154-8621-D_ZBA_04_01.pdf) |
| MS 362 C-MQ                    |   124 | [Open](PDFs/0458-156-8621-A_ZBA_01_00.pdf) |
| MS 362 C-Q                     |   136 | [Open](PDFs/0458-543-8621-C_ZBA_01_01.pdf) |
| MS 400 C-M                     |   108 | [Open](PDFs/0458-788-8621-B_ZBA_01_01.pdf) |
| MS 400.1                       |   104 | [Open](PDFs/0458-788-8602-B_ZBA_01_01.pdf) |
| MS 441 C-M                     |   132 | [Open](PDFs/0458-557-8621-B_ZBA_03_02.pdf) |
| MS 441 C-Q                     |   132 | [Open](PDFs/0458-152-8621-A_ZBA_01_00.pdf) |
| MS 460 Magnum Rescue Saw       |   140 | [Open](PDFs/0458-179-8621_ZBA_01_00.pdf)   |
| MS 461                         |   136 | [Open](PDFs/0458-773-8621-A_ZBA_15_02.pdf) |
| MS 461 Rescue Saw              |   148 | [Open](PDFs/0458-776-8621-A_ZBA_13_01.PDF) |
| MS 462                         |   112 | [Open](PDFs/0458-786-8621-B_ZBA_01_01.pdf) |
| MS 462 C-M                     |   108 | [Open](PDFs/0458-790-8621-B_ZBA_01_01.pdf) |
| MS 462 C-M R                   |   116 | [Open](PDFs/0458-787-8621-B_ZBA_01_01.pdf) |
| MS 500i                        |   104 | [Open](PDFs/0458-809-8621-B_ZBA_02_01.pdf) |
| MS 661                         |   112 | [Open](PDFs/0458-758-8621-C_ZBA_01_01.pdf) |
| MS 661 C-M                     |   108 | [Open](PDFs/0458-759-8621-D_ZBA_01_01.pdf) |
| MS 880                         |   132 | [Open](PDFs/0458-216-8621-A_ZBA_17_02.pdf) |
| MS 881                         |   108 | [Open](PDFs/0458-890-8621-C_ZBA_03_01.pdf) |
| MSA 60.0 C, 70.0 C             |   100 | [Open](PDFs/0458-022-8601-A_ZBA_04_01.pdf) |
| MSA 80.0 C                     |   100 | [Open](PDFs/0458-023-8601-A_ZBA_03_01.pdf) |
| MSA 120 C, MSA 140 C           |   136 | [Open](PDFs/0458-716-8621-E_ZBA_06_02.pdf) |
| MSA 160 C, 200 C               |   124 | [Open](PDFs/0458-701-8621-E_ZBA_05_02.pdf) |
| MSA 160 C, 200 C               |   120 | [Open](PDFs/0458-701-8621-D_ZBA_04_01.pdf) |
| MSA 160.0 C, 200.0 C, 220.0 C  |   108 | [Open](PDFs/0458-024-8601-A_ZBA_06_01.pdf) |
| MSA 161 T                      |   104 | [Open](PDFs/0458-791-8621-D_ZBA_03_01.pdf) |
| MSA 190.0 T                    |   108 | [Open](PDFs/0458-061-8601-A_ZBA_02_01.pdf) |
| MSA 220 C                      |   140 | [Open](PDFs/0458-795-8621-C_ZBA_03_02.pdf) |
| MSA 220.0 T, 220.0 TC          |   112 | [Open](PDFs/0458-007-8601-B_ZBA_03_01.pdf) |
| MSA 260.0 C, 260.0 C-O         |   108 | [Open](PDFs/0458-094-8601-A_ZBA_02_01.pdf) |
| MSA 300.0, 300.0 C             |   104 | [Open](PDFs/0458-009-8602-B_ZBA_05_01.pdf) |
| MSA 300.1, 300.1 C             |   108 | [Open](PDFs/0458-009-8603-B_ZBA_02_01.pdf) |
| MSA 600.0 C                    |   108 | [Open](PDFs/0460-003-8600-A_ZBA_01_01.pdf) |
| MSE 140 C, 160 C, 180 C, 200 C |    96 | [Open](PDFs/0458-181-8621_ZBA_01_00.pdf)   |
| MSE 141 C                      |    84 | [Open](PDFs/0458-729-8621-B_ZBA_01_01.pdf) |
| MSE 170 C, 210 C               |   104 | [Open](PDFs/0458-756-8621-B_ZBA_06_02.pdf) |
| MSE 220                        |    84 | [Open](PDFs/0458-182-8621_ZBA_01_00.pdf)   |
| MSE 250 C                      |   100 | [Open](PDFs/0458-764-8621-B_ZBA_05_02.pdf) |

</details>

<details>
<summary><b>🌲 Pole pruners and pruners</b> (22 manuals)</summary>

| Model or title          | Pages | PDF                                        |
| ----------------------- | ----: | ------------------------------------------ |
| GTA 20.0                |    72 | [Open](PDFs/0458-694-8611-A_ZBA_01_01.pdf) |
| GTA 26                  |    76 | [Open](PDFs/0458-694-8621-B_ZBA_04_01.pdf) |
| GTA 30.0                |    76 | [Open](PDFs/0458-086-8601-A_ZBA_03_01.pdf) |
| GTA 40.0                |    84 | [Open](PDFs/0458-054-8601-B_ZBA_01_01.pdf) |
| HT                      |    72 | [Open](PDFs/0458-402-8621-B_ZBA_03_02.pdf) |
| HT 56 C                 |   104 | [Open](PDFs/0458-555-8621-C_ZBA_01_01.pdf) |
| HT 56 C                 |    92 | [Open](PDFs/0458-555-8621-E_ZBA_02_01.pdf) |
| HT 100, 101, 130, 131   |   104 | [Open](PDFs/0458-246-8621-F_ZBA_02_01.pdf) |
| HT 102, 103, 132, 133   |   104 | [Open](PDFs/0458-435-8621-A_ZBA_04_02.pdf) |
| HT 105, 134, 135        |    96 | [Open](PDFs/0458-699-8621-B_ZBA_02_01.pdf) |
| HT 131                  |   104 | [Open](PDFs/0458-496-8621-A_ZBA_04_02.pdf) |
| HT 250                  |    96 | [Open](PDFs/0458-275-8621-E_ZBA_01_01.PDF) |
| HT 250                  |    92 | [Open](PDFs/0458-275-8621-H_ZBA_01_01.pdf) |
| HT 250                  |    96 | [Open](PDFs/0458-275-8621-C_ZBA_01_01.pdf) |
| HT-KM                   |    60 | [Open](PDFs/0458-473-8621-E_ZBA_02_01.pdf) |
| HTA 30.0                |    84 | [Open](PDFs/0458-089-8601-A_ZBA_01_01.pdf) |
| HTA 50.0                |    80 | [Open](PDFs/0458-813-8621-B_ZBA_03_01.pdf) |
| HTA 65, 85              |    96 | [Open](PDFs/0458-766-8621-B_ZBA_08_02.pdf) |
| HTA 66, 86              |    88 | [Open](PDFs/0458-191-8621-B_ZBA_03_01.pdf) |
| HTA 135                 |    88 | [Open](PDFs/0458-698-8621-B_ZBA_03_01.pdf) |
| HTA 140.0, 150.1, 160.1 |   144 | [Open](PDFs/0458-038-8803-A_ZBA_01_01.pdf) |
| HTA 150.0, 160.0        |    96 | [Open](PDFs/0458-038-8601-A_ZBA_03_01.pdf) |

</details>

<details>
<summary><b>🌿 KombiSystem and attachments</b> (29 manuals)</summary>

| Model or title  | Pages | PDF                                        |
| --------------- | ----: | ------------------------------------------ |
| BF-KM           |    36 | [Open](PDFs/0458-478-8621-C_ZBA_03_01.pdf) |
| BG-KM           |    24 | [Open](PDFs/0458-548-8621-C_ZBA_02_01.pdf) |
| FBD-KM          |    40 | [Open](PDFs/0458-590-8621-B_ZBA_02_01.pdf) |
| FCB-KM          |    40 | [Open](PDFs/0458-471-8621-B_ZBA_04_01.pdf) |
| FCB-KM          |    48 | [Open](PDFs/0458-471-8621_ZBA_01_01.pdf)   |
| FCS-KM          |    48 | [Open](PDFs/0458-472-8621-A_ZBA_06_01.PDF) |
| FCS-KM          |    40 | [Open](PDFs/0458-472-8621-D_ZBA_03_01.pdf) |
| FCS-KM          |    48 | [Open](PDFs/0458-472-8621_ZBA_01_01.pdf)   |
| FS-KM           |    76 | [Open](PDFs/0458-407-8621-C_ZBA_06_01.pdf) |
| FS-KM           |    68 | [Open](PDFs/0458-407-8621_ZBA_01_01.pdf)   |
| FSB-KM          |    40 | [Open](PDFs/0458-541-8621-C_ZBA_03_01.pdf) |
| FSS-KM          |    72 | [Open](PDFs/0458-861-8601-A_ZBA_06_01.pdf) |
| HL-KM           |    48 | [Open](PDFs/0458-475-8621-C_ZBA_02_01.PDF) |
| HL-KM           |    40 | [Open](PDFs/0458-475-8621-F_ZBA_02_01.pdf) |
| KB-KM, KW-KM    |    40 | [Open](PDFs/0458-479-8621-B_ZBA_05_01.pdf) |
| KM 56 R         |    60 | [Open](PDFs/0458-540-8621-D_ZBA_05_01.pdf) |
| KM 90 R         |    68 | [Open](PDFs/0458-465-8621-C_ZBA_01_01.pdf) |
| KM 91 R         |    56 | [Open](PDFs/0458-468-8621-B_ZBA_05_01.pdf) |
| KM 94 R         |    60 | [Open](PDFs/0458-467-8621-C_ZBA_05_01.pdf) |
| KM 110 R        |    68 | [Open](PDFs/0458-464-8621-E_ZBA_07_01.pdf) |
| KM 111 R, 131 R |    56 | [Open](PDFs/0458-436-8621-B_ZBA_05_01.pdf) |
| KM 130 R        |    68 | [Open](PDFs/0458-466-8621-A_ZBA_08_01.pdf) |
| KMA 80.0 R      |    76 | [Open](PDFs/0458-030-8601-B_ZBA_06_01.pdf) |
| KMA 120.0 R     |    76 | [Open](PDFs/0458-031-8601-B_ZBA_06_01.pdf) |
| KMA 130 R       |   100 | [Open](PDFs/0458-805-8621-B_ZBA_04_02.pdf) |
| KMA 135 R       |    80 | [Open](PDFs/0458-687-8621-B_ZBA_03_01.pdf) |
| KMA 140.0 R     |    80 | [Open](PDFs/0458-687-8601-A_ZBA_01_01.pdf) |
| KMA 200.0 R     |    72 | [Open](PDFs/0458-192-8601-A_ZBA_06_01.pdf) |
| RG-KM           |    44 | [Open](PDFs/0458-811-8621-B_ZBA_03_01.pdf) |

</details>

<details>
<summary><b>🌾 Trimmers, brushcutters and edgers</b> (86 manuals)</summary>

| Model or title             | Pages | PDF                                        |
| -------------------------- | ----: | ------------------------------------------ |
| FC 56 C                    |    76 | [Open](PDFs/0458-545-8621-F_ZBA_06_01.pdf) |
| FC 70                      |    84 | [Open](PDFs/0458-571-8621-C_ZBA_01_01.pdf) |
| FC 70                      |    76 | [Open](PDFs/0458-571-8621-F_ZBA_03_01.pdf) |
| FC 75                      |    82 | [Open](PDFs/L000014688.pdf)                |
| FC 85                      |    82 | [Open](PDFs/L000014689.pdf)                |
| FC 90                      |    89 | [Open](PDFs/0458-237-8621-E_ZBA_01_01.pdf) |
| FC 90                      |    84 | [Open](PDFs/0458-237-8621-F_ZBA_01_01.pdf) |
| FC 91                      |    72 | [Open](PDFs/0458-229-8621-B_ZBA_06_01.pdf) |
| FC 95, 110                 |    84 | [Open](PDFs/0458-240-8621-F_ZBA_03_01.pdf) |
| FC 96, 111                 |    72 | [Open](PDFs/0458-299-8621-B_ZBA_06_01.pdf) |
| FC 100                     |    90 | [Open](PDFs/L000014687.pdf)                |
| FC-MM                      |    32 | [Open](PDFs/0458-481-8621-A_ZBA_01_01.pdf) |
| FCA 80.0                   |    60 | [Open](PDFs/0458-032-8601-A_ZBA_04_01.pdf) |
| FCA 135                    |    68 | [Open](PDFs/0458-825-8621-B_ZBA_03_01.pdf) |
| FCA 135.0                  |    64 | [Open](PDFs/0458-825-8601-A_ZBA_01_01.pdf) |
| FCA 140                    |    68 | [Open](PDFs/0458-859-8621-B_ZBA_04_01.pdf) |
| FCA 140.0                  |   100 | [Open](PDFs/0458-859-8801-A_ZBA_01_01.pdf) |
| FCS                        |    52 | [Open](PDFs/0458-406-8621_ZBA_01_01.pdf)   |
| FCS                        |    52 | [Open](PDFs/0458-406-8621-A_ZBA_06_02.pdf) |
| FH                         |    48 | [Open](PDFs/0458-226-8621-B_ZBA_03_02.pdf) |
| FH                         |    48 | [Open](PDFs/0458-226-8621-A_ZBA_01_01.pdf) |
| FS 38                      |    76 | [Open](PDFs/0458-234-8601-B_ZBA_05_01.pdf) |
| FS 40, 50                  |    80 | [Open](PDFs/0458-546-8621-E_ZBA_03_01.pdf) |
| FS 45, 46                  |    92 | [Open](PDFs/0458-232-8621-C_ZBA_01_01.pdf) |
| FS 55                      |   104 | [Open](PDFs/0458-233-8621-C_ZBA_01_01.pdf) |
| FS 56                      |    96 | [Open](PDFs/0458-547-8621-E_ZBA_06_01.pdf) |
| FS 70                      |    96 | [Open](PDFs/0458-570-8621-D_ZBA_01_01.pdf) |
| FS 70                      |    88 | [Open](PDFs/0458-570-8621-F_ZBA_06_01.pdf) |
| FS 90                      |   116 | [Open](PDFs/0458-260-8621-D_ZBA_10_01.pdf) |
| FS 91, 91 R                |   108 | [Open](PDFs/0458-426-8621-B_ZBA_07_01.pdf) |
| FS 91.0                    |   112 | [Open](PDFs/0458-426-8601-A_ZBA_03_01.pdf) |
| FS 94 R                    |   100 | [Open](PDFs/0458-593-8621-C_ZBA_08_01.pdf) |
| FS 110                     |   116 | [Open](PDFs/0458-254-8621-D_ZBA_09_01.pdf) |
| FS 110                     |   116 | [Open](PDFs/0458-254-8621-C_ZBA_01_01.pdf) |
| FS 111 RX                  |    80 | [Open](PDFs/0458-431-8621-B_ZBA_03_01.pdf) |
| FS 111, 111 R              |   112 | [Open](PDFs/0458-430-8621-B_ZBA_05_01.pdf) |
| FS 120, 200, 250           |   108 | [Open](PDFs/0458-250-8621-C_ZBA_01_01.pdf) |
| FS 130                     |   116 | [Open](PDFs/0458-258-8621-D_ZBA_12_01.pdf) |
| FS 131, 131 R              |   112 | [Open](PDFs/0458-432-8621-B_ZBA_06_01.pdf) |
| FS 131.0, 131.0 R          |   112 | [Open](PDFs/0458-432-8601-A_ZBA_04_01.pdf) |
| FS 240                     |   128 | [Open](PDFs/0458-860-8621-A_ZBA_03_02.pdf) |
| FS 240 R                   |   124 | [Open](PDFs/0458-891-8621-A_ZBA_03_02.pdf) |
| FS 240, 240 R              |   132 | [Open](PDFs/0458-742-8621-F_ZBA_08_02.pdf) |
| FS 240, 240 R              |   124 | [Open](PDFs/0458-742-8621-D_ZBA_01_01.pdf) |
| FS 251                     |    92 | [Open](PDFs/0458-852-8601-C_ZBA_02_01.pdf) |
| FS 251 R                   |    92 | [Open](PDFs/0458-853-8601-C_ZBA_02_01.pdf) |
| FS 251.0                   |    92 | [Open](PDFs/0458-852-8602-A_ZBA_02_01.pdf) |
| FS 251.0 R                 |    88 | [Open](PDFs/0458-853-8602-A_ZBA_01_01.pdf) |
| FS 260 C, 360 C            |   124 | [Open](PDFs/0458-743-8621-B_ZBA_01_01.pdf) |
| FS 300, 350, 400, 450, 480 |   100 | [Open](PDFs/0458-255-8621-A_ZBA_01_01.pdf) |
| FS 310                     |   108 | [Open](PDFs/0458-273-8621-D_ZBA_07_01.pdf) |
| FS 311                     |   100 | [Open](PDFs/0458-433-8621-B_ZBA_04_01.pdf) |
| FS 360 C                   |   120 | [Open](PDFs/0458-731-8621-A_ZBA_08_02.pdf) |
| FS 361 C-M, 461 C-M        |    88 | [Open](PDFs/0458-838-8601-B_ZBA_02_01.pdf) |
| FS 361.0 C-M, 461.0 C-M    |    88 | [Open](PDFs/0458-838-8602-A_ZBA_03_01.pdf) |
| FS 460 C-M, 490 C-M        |   116 | [Open](PDFs/0458-746-8621-C_ZBA_09_02.pdf) |
| FS 500, 550                |   104 | [Open](PDFs/0458-398-8621_ZBA_01_01.pdf)   |
| FS 510 C, 560 C            |   128 | [Open](PDFs/0458-772-8621-A_ZBA_10_02.pdf) |
| FS 561 C-M                 |   108 | [Open](PDFs/0458-856-8621-B_ZBA_03_01.pdf) |
| FS 561.0 C-M               |   112 | [Open](PDFs/0458-856-8601-A_ZBA_03_01.pdf) |
| FS-MM                      |    40 | [Open](PDFs/0458-480-8621-B_ZBA_01_01.pdf) |
| FSA 30.0                   |    72 | [Open](PDFs/0458-039-8601-A_ZBA_05_01.pdf) |
| FSA 45                     |    60 | [Open](PDFs/0458-718-8621-B_ZBA_01_01.pdf) |
| FSA 50.0                   |    76 | [Open](PDFs/0458-070-8601-A_ZBA_01_01.pdf) |
| FSA 56                     |    76 | [Open](PDFs/0458-713-8621-A_ZBA_03_01.pdf) |
| FSA 57                     |    72 | [Open](PDFs/0458-806-8621-C_ZBA_02_01.pdf) |
| FSA 57                     |    80 | [Open](PDFs/0458-806-8621-A_ZBA_01_01.PDF) |
| FSA 60 R                   |    64 | [Open](PDFs/0458-832-8621-B_ZBA_04_01.pdf) |
| FSA 60.0 R                 |    68 | [Open](PDFs/0458-832-8601-A_ZBA_01_01.pdf) |
| FSA 65, 85                 |    68 | [Open](PDFs/0458-284-8621-A_ZBA_10_02.pdf) |
| FSA 70.0 R                 |    68 | [Open](PDFs/0458-063-8601-A_ZBA_04_01.pdf) |
| FSA 80.0                   |    88 | [Open](PDFs/0458-026-8601-A_ZBA_06_01.pdf) |
| FSA 80.0 R                 |    88 | [Open](PDFs/0458-027-8601-B_ZBA_06_01.pdf) |
| FSA 86 R                   |    68 | [Open](PDFs/0458-833-8621-B_ZBA_02_01.pdf) |
| FSA 90 R                   |    76 | [Open](PDFs/0458-709-8621-A_ZBA_10_02.pdf) |
| FSA 110.0 R                |    72 | [Open](PDFs/0458-064-8601-A_ZBA_02_01.pdf) |
| FSA 120.0                  |    96 | [Open](PDFs/0458-028-8601-A_ZBA_05_01.pdf) |
| FSA 120.0 R                |    96 | [Open](PDFs/0458-029-8601-B_ZBA_04_01.pdf) |
| FSA 130 R                  |   132 | [Open](PDFs/0458-725-8621-B_ZBA_05_02.pdf) |
| FSA 135                    |   100 | [Open](PDFs/0458-602-8621-B_ZBA_03_01.pdf) |
| FSA 135 R                  |   100 | [Open](PDFs/0458-662-8621-B_ZBA_03_01.pdf) |
| FSA 140.0 R                |   148 | [Open](PDFs/0458-662-8803-A_ZBA_02_01.pdf) |
| FSA 200.0 R                |   100 | [Open](PDFs/0458-041-8601-A_ZBA_05_01.pdf) |
| FSA 400.0                  |    88 | [Open](PDFs/0458-066-8601-A_ZBA_03_01.pdf) |
| FSA 400.0 K                |    84 | [Open](PDFs/0458-067-8601-A_ZBA_02_01.pdf) |
| FSE 60                     |    44 | [Open](PDFs/0458-238-8621-B_ZBA_02_01.pdf) |

</details>

<details>
<summary><b>✂️ Hedge trimmers</b> (44 manuals)</summary>

| Model or title            | Pages | PDF                                        |
| ------------------------- | ----: | ------------------------------------------ |
| HL                        |    52 | [Open](PDFs/0458-401-8621-C_ZBA_02_02.pdf) |
| HL 45                     |    76 | [Open](PDFs/0458-405-8621_ZBA_01_01.pdf)   |
| HL 45                     |    76 | [Open](PDFs/0458-405-8621-B_ZBA_01_01.pdf) |
| HL 56 K                   |    64 | [Open](PDFs/0458-569-8621-B_ZBA_02_01.pdf) |
| HL 75, HL 75 K            |    74 | [Open](PDFs/L000014691.pdf)                |
| HL 90                     |    72 | [Open](PDFs/0458-445-8621-D_ZBA_01_01.pdf) |
| HL 91 K                   |    72 | [Open](PDFs/0458-517-8621-C_ZBA_05_01.pdf) |
| HL 94                     |    80 | [Open](PDFs/0458-519-8621-D_ZBA_05_01.pdf) |
| HL 100                    |    80 | [Open](PDFs/0458-388-8621-F_ZBA_01_01.pdf) |
| HLA 40.0                  |    68 | [Open](PDFs/0458-085-8601-A_ZBA_02_01.pdf) |
| HLA 56                    |    64 | [Open](PDFs/0458-816-8601-B_ZBA_03_01.pdf) |
| HLA 65, 85                |    80 | [Open](PDFs/0458-765-8621-B_ZBA_09_02.pdf) |
| HLA 66, 86                |    72 | [Open](PDFs/0458-185-8621-B_ZBA_03_01.pdf) |
| HLA 135, 135 K            |    76 | [Open](PDFs/0458-683-8621-B_ZBA_03_01.pdf) |
| HLA 140.0, 140.0 K, 150.0 |   120 | [Open](PDFs/0458-683-8803-A_ZBA_02_01.pdf) |
| HS 45                     |    72 | [Open](PDFs/0458-253-8621-A_ZBA_01_01.pdf) |
| HS 45                     |    60 | [Open](PDFs/0458-253-8601-B_ZBA_03_01.pdf) |
| HS 46, 56                 |    68 | [Open](PDFs/0458-447-8621-D_ZBA_05_01.pdf) |
| HS 46, 56                 |    76 | [Open](PDFs/0458-447-8621-A_ZBA_09_01.pdf) |
| HS 81                     |    76 | [Open](PDFs/0458-442-8621-C_ZBA_01_01.pdf) |
| HS 82                     |    68 | [Open](PDFs/0458-448-8621-C_ZBA_06_01.pdf) |
| HS 85                     |    62 | [Open](PDFs/L000014692.pdf)                |
| HS 86                     |    76 | [Open](PDFs/0458-443-8621-B_ZBA_01_01.pdf) |
| HS 87                     |    76 | [Open](PDFs/0458-449-8621-A_ZBA_07_01.PDF) |
| HS 87                     |    68 | [Open](PDFs/0458-449-8621-C_ZBA_06_01.pdf) |
| HSA 25                    |    80 | [Open](PDFs/0458-708-8621-A_ZBA_03_01.PDF) |
| HSA 26                    |    64 | [Open](PDFs/0458-601-8601-A_ZBA_03_01.pdf) |
| HSA 30.0, 40.0            |    60 | [Open](PDFs/0458-037-8602-A_ZBA_01_01.pdf) |
| HSA 45                    |    56 | [Open](PDFs/0458-717-8621-C_ZBA_01_01.pdf) |
| HSA 50.0                  |    60 | [Open](PDFs/0458-018-8601-A_ZBA_02_01.pdf) |
| HSA 50.1                  |    60 | [Open](PDFs/0458-018-8602-A_ZBA_03_01.pdf) |
| HSA 50.2                  |    88 | [Open](PDFs/0458-018-8803-A_ZBA_01_01.pdf) |
| HSA 56                    |    80 | [Open](PDFs/0458-714-8621-A_ZBA_07_02.pdf) |
| HSA 60.0                  |    64 | [Open](PDFs/0458-019-8601-A_ZBA_02_01.pdf) |
| HSA 60.1                  |    60 | [Open](PDFs/0458-019-8602-A_ZBA_03_01.pdf) |
| HSA 66                    |    64 | [Open](PDFs/0458-703-8621-B_ZBA_01_02.pdf) |
| HSA 94 R, 94 T            |    96 | [Open](PDFs/0458-005-8621-A_ZBA_04_02.pdf) |
| HSA 94 R, 94 T            |    88 | [Open](PDFs/0458-722-8621-A_ZBA_01_01.PDF) |
| HSA 100.0                 |    60 | [Open](PDFs/0458-020-8601-A_ZBA_02_01.pdf) |
| HSA 130.0 R, 130.0 T      |    68 | [Open](PDFs/0458-021-8601-B_ZBA_04_01.pdf) |
| HSA 140.0 R, HSA 140.0 T  |    64 | [Open](PDFs/0458-068-8601-A_ZBA_02_01.pdf) |
| HSA 150.0 R, HSA 150.0 T  |    64 | [Open](PDFs/0458-069-8601-A_ZBA_04_01.pdf) |
| HSE 52                    |    36 | [Open](PDFs/0458-762-8621-C_ZBA_01_01.pdf) |
| HSE 60, 70                |    44 | [Open](PDFs/0458-446-8621-A_ZBA_05_01.PDF) |

</details>

<details>
<summary><b>🍂 Blowers and shredder vacs</b> (36 manuals)</summary>

| Model or title            | Pages | PDF                                        |
| ------------------------- | ----: | ------------------------------------------ |
| BG 50                     |    56 | [Open](PDFs/0458-425-8621-D_ZBA_06_01.pdf) |
| BG 55, 65, 85, SH 55, 85  |    76 | [Open](PDFs/0458-295-8621-A_ZBA_01_01.pdf) |
| BG 56, 66, 86, SH 56, 86  |    76 | [Open](PDFs/0458-296-8621-C_ZBA_09_01.PDF) |
| BG 56, 66, 86, SH 56, 86  |    68 | [Open](PDFs/0458-296-8621-E_ZBA_05_01.pdf) |
| BGA 30.0                  |    52 | [Open](PDFs/0458-062-8601-A_ZBA_02_01.pdf) |
| BGA 30.0                  |    52 | [Open](PDFs/0458-062-8602-A_ZBA_01_01.pdf) |
| BGA 45                    |    44 | [Open](PDFs/0458-719-8621-B_ZBA_01_01.pdf) |
| BGA 50.0                  |    52 | [Open](PDFs/0458-051-8601-A_ZBA_03_01.pdf) |
| BGA 50.1                  |    76 | [Open](PDFs/0458-051-8802-A_ZBA_01_01.pdf) |
| BGA 56                    |    64 | [Open](PDFs/0458-712-8621-A_ZBA_01_01.pdf) |
| BGA 57                    |    68 | [Open](PDFs/0458-807-8621-A_ZBA_02_02.pdf) |
| BGA 57                    |    48 | [Open](PDFs/0458-807-8621-B_ZBA_02_01.pdf) |
| BGA 60                    |    48 | [Open](PDFs/0458-008-8601-B_ZBA_03_01.pdf) |
| BGA 85                    |    56 | [Open](PDFs/0458-286-8621-A_ZBA_09_02.pdf) |
| BGA 86                    |    52 | [Open](PDFs/0458-824-8621-C_ZBA_03_01.pdf) |
| BGA 100                   |    48 | [Open](PDFs/0458-711-8621-C_ZBA_02_01.pdf) |
| BGA 110.0                 |    80 | [Open](PDFs/0458-711-8811-A_ZBA_01_01.pdf) |
| BGA 160.0                 |    56 | [Open](PDFs/0458-058-8602-A_ZBA_02_01.pdf) |
| BGA 200                   |    64 | [Open](PDFs/0458-812-8621-B_ZBA_03_01.pdf) |
| BGA 250.0                 |    56 | [Open](PDFs/0458-056-8601-A_ZBA_04_01.pdf) |
| BGA 300.0                 |    72 | [Open](PDFs/0458-724-8601-A_ZBA_02_02.pdf) |
| BGA 300.1                 |    52 | [Open](PDFs/0458-724-8602-A_ZBA_03_01.pdf) |
| BGE 61, 71                |    48 | [Open](PDFs/0458-290-8621-A_ZBA_14_01.pdf) |
| BGE 61, 71                |    40 | [Open](PDFs/0458-290-8621-E_ZBA_02_01.pdf) |
| BGE 61, 71                |    36 | [Open](PDFs/0458-290-8621-D_ZBA_01_01.pdf) |
| BR 200                    |    64 | [Open](PDFs/0458-455-8621-E_ZBA_04_01.pdf) |
| BR 350, 430               |    68 | [Open](PDFs/0458-456-8621-F_ZBA_02_01.pdf) |
| BR 380                    |    74 | [Open](PDFs/L000014686.pdf)                |
| BR 420                    |    76 | [Open](PDFs/0458-373-8621-B_ZBA_01_01.pdf) |
| BR 450, 450 C             |    68 | [Open](PDFs/0458-391-8621-B_ZBA_03_01.pdf) |
| BR 500, 550, 600          |    84 | [Open](PDFs/0458-452-8621-H_ZBA_11_01.pdf) |
| BR 500, BR 600            |    60 | [Open](PDFs/0458-452-8621-K_ZBA_04_01.pdf) |
| BR 700, BR 700 X          |    64 | [Open](PDFs/0458-459-8621-F_ZBA_03_01.pdf) |
| BR 800, BR 800 X          |    72 | [Open](PDFs/0458-490-8621-B_ZBA_05_01.pdf) |
| BRA 200.0, 280.0, 280.0 B |   100 | [Open](PDFs/0458-072-8801-A_ZBA_01_01.pdf) |
| BRA 500.0 B, 600.0 B      |    64 | [Open](PDFs/0458-060-8601-A_ZBA_04_01.pdf) |

</details>

<details>
<summary><b>🧱 Cut-off machines</b> (13 manuals)</summary>

| Model or title    | Pages | PDF                                        |
| ----------------- | ----: | ------------------------------------------ |
| TS 410, 420       |   112 | [Open](PDFs/0458-370-8621-K_ZBA_02_01.pdf) |
| TS 440            |   116 | [Open](PDFs/0458-520-8621-E_ZBA_02_01.pdf) |
| TS 460            |   102 | [Open](PDFs/L000014702.pdf)                |
| TS 480i, 500i     |   112 | [Open](PDFs/0458-753-8621-E_ZBA_04_01.pdf) |
| TS 700, 800       |   116 | [Open](PDFs/0458-572-8621-G_ZBA_04_01.pdf) |
| TS 710.0i, 910.0i |   100 | [Open](PDFs/0458-042-8601-A_ZBA_01_01.pdf) |
| TSA 230           |    96 | [Open](PDFs/0458-707-8621-D_ZBA_03_01.pdf) |
| TSA 230.1         |    92 | [Open](PDFs/0458-707-8601-A_ZBA_03_01.pdf) |
| TSA 300.0         |    96 | [Open](PDFs/0458-055-8601-A_ZBA_05_01.pdf) |
| TSA 300.1         |    92 | [Open](PDFs/0460-001-8601-A_ZBA_01_01.pdf) |
| TSA 350.0         |    96 | [Open](PDFs/0458-055-8611-A_ZBA_01_01.pdf) |
| TSA 350.1         |    96 | [Open](PDFs/0460-001-8602-A_ZBA_03_01.pdf) |
| TSA 500.0-B       |   100 | [Open](PDFs/0458-084-8601-A_ZBA_01_01.pdf) |

</details>

<details>
<summary><b>💦 Pressure washers</b> (9 manuals)</summary>

| Model or title         | Pages | PDF                                        |
| ---------------------- | ----: | ------------------------------------------ |
| RE 80.0                |    52 | [Open](PDFs/0458-001-8621-B_ZBA_01_01.pdf) |
| RE 90                  |    84 | [Open](PDFs/0458-814-8621-A_ZBA_05_02.pdf) |
| RE 90.0 PLUS           |    52 | [Open](PDFs/0458-003-8621-B_ZBA_01_01.pdf) |
| RE 100.0 PLUS CONTROL  |    56 | [Open](PDFs/0458-004-8621-B_ZBA_01_01.pdf) |
| RE 110 PLUS            |    56 | [Open](PDFs/0458-834-8621-B_ZBA_01_01.pdf) |
| RE 110 PLUS            |    80 | [Open](PDFs/0458-620-8621-A_ZBA_03_02.pdf) |
| RE 140.0 VARIO CONTROL |    60 | [Open](PDFs/0458-863-8601-B_ZBA_01_01.pdf) |
| REA 60.0 PLUS          |    68 | [Open](PDFs/0458-046-8601-A_ZBA_05_01.pdf) |
| REA 100.0 PLUS         |    68 | [Open](PDFs/0458-047-8601-A_ZBA_05_01.pdf) |

</details>

<details>
<summary><b>🌱 Lawn mowers</b> (35 manuals)</summary>

| Model or title                  | Pages | PDF                                        |
| ------------------------------- | ----: | ------------------------------------------ |
| iMOW® 5.0 EVO, 6.0 EVO, 7.0 EVO |   112 | [Open](PDFs/0458-012-8601-A_ZBA_06_01.pdf) |
| RM 453.3 T                      |    64 | [Open](PDFs/0478-111-8604-A_ZBA_02_01.pdf) |
| RM 453.3 V                      |    60 | [Open](PDFs/0478-111-8605-A_ZBA_03_01.pdf) |
| RM 453.5 T                      |    88 | [Open](PDFs/0460-111-8801-A_ZBA_01_01.pdf) |
| RM 453.5 V                      |    88 | [Open](PDFs/0460-111-8802-A_ZBA_01_01.pdf) |
| RM 655.0 V                      |    56 | [Open](PDFs/0478-111-8601-B_ZBA_03_01.pdf) |
| RM 655.1 VS                     |    64 | [Open](PDFs/0478-111-8602-B_ZBA_02_01.pdf) |
| RM 655.1 YS                     |    64 | [Open](PDFs/0478-111-8603-A_ZBA_05_01.pdf) |
| RM 756.1 YC                     |    64 | [Open](PDFs/0478-111-8600-B_ZBA_03_01.pdf) |
| RMA 7.0 RV                      |    88 | [Open](PDFs/0478-131-8603-A_ZBA_03_01.pdf) |
| RMA 348.0                       |    72 | [Open](PDFs/0478-131-8677-A_ZBA_02_01.pdf) |
| RMA 348.0 V                     |    76 | [Open](PDFs/0478-131-8678-A_ZBA_02_01.pdf) |
| RMA 348.1                       |   104 | [Open](PDFs/0478-131-8800-A_ZBA_01_01.pdf) |
| RMA 351.1 V                     |   112 | [Open](PDFs/0460-131-8801-A_ZBA_01_01.pdf) |
| RMA 353.0                       |    76 | [Open](PDFs/0478-131-8679-A_ZBA_02_01.pdf) |
| RMA 353.0 V                     |    76 | [Open](PDFs/0478-131-8680-A_ZBA_02_01.pdf) |
| RMA 353.1 V                     |   112 | [Open](PDFs/0478-131-8803-A_ZBA_01_01.pdf) |
| RMA 370                         |    76 | [Open](PDFs/0458-702-8621-B_ZBA_01_01.pdf) |
| RMA 410 C                       |    72 | [Open](PDFs/0458-715-8621-A_ZBA_02_01.pdf) |
| RMA 448.3 V                     |    80 | [Open](PDFs/0478-131-8601-A_ZBA_04_01.pdf) |
| RMA 453.3 PV                    |    84 | [Open](PDFs/0478-131-8630-A_ZBA_02_01.pdf) |
| RMA 453.4 PV                    |   128 | [Open](PDFs/0460-131-8806-A_ZBA_02_01.pdf) |
| RMA 460                         |    80 | [Open](PDFs/0458-796-8621-B_ZBA_02_02.pdf) |
| RMA 460.0 V                     |    90 | [Open](PDFs/0458-818-8621-A_ZBA_08_02.pdf) |
| RMA 510                         |    80 | [Open](PDFs/0458-723-8621-B_ZBA_02_02.pdf) |
| RMA 510.0 V                     |    92 | [Open](PDFs/0458-819-8621-A_ZBA_05_02.pdf) |
| RMA 756.0 V                     |    92 | [Open](PDFs/0478-131-8605-A_ZBA_05_01.pdf) |
| RMA 765.0 V                     |    76 | [Open](PDFs/0478-131-3038-B_ZBA_03_01.pdf) |
| RMI 422 P                       |   188 | [Open](PDFs/0478-131-3045-C_ZBA_01_02.pdf) |
| RMI 422 P (USA)                 |   184 | [Open](PDFs/0478-131-3035-B_ZBA_01_01.PDF) |
| RMI 422 PC-L                    |   200 | [Open](PDFs/0478-131-3050-A_ZBA_05_02.pdf) |
| RMI 522.0 C                     |   204 | [Open](PDFs/0478-131-3065-B_ZBA_02_02.pdf) |
| RMI 632 P                       |   196 | [Open](PDFs/0478-131-3046-C_ZBA_01_02.pdf) |
| RMI 632 P (USA)                 |   192 | [Open](PDFs/0478-131-3036-B_ZBA_01_01.PDF) |
| RMI 632 PC-L                    |   200 | [Open](PDFs/0478-131-3052-A_ZBA_01_01.pdf) |

</details>

<details>
<summary><b>🔋 Batteries, chargers and power accessories</b> (14 manuals)</summary>

| Model or title                        | Pages | PDF                                        |
| ------------------------------------- | ----: | ------------------------------------------ |
| ADA 1000                              |    32 | [Open](PDFs/0458-050-8601-A_ZBA_04_01.pdf) |
| ADG 1                                 |    20 | [Open](PDFs/0458-556-8621-A_ZBA_09_01.pdf) |
| ADG 2                                 |    16 | [Open](PDFs/0458-757-8621-B_ZBA_08_01.pdf) |
| AL 1, 5, 5-2                          |    24 | [Open](PDFs/0458-967-8601-A_ZBA_02_01.pdf) |
| AL 101                                |    20 | [Open](PDFs/0458-013-8601-B_ZBA_01_01.pdf) |
| AL 101, 300, 500                      |    32 | [Open](PDFs/0458-511-8621-D_ZBA_04_02.pdf) |
| AL 101.1                              |    28 | [Open](PDFs/0458-090-8801-A_ZBA_01_01.pdf) |
| AL 301, 501                           |    24 | [Open](PDFs/0458-010-8621-B_ZBA_02_01.pdf) |
| AL 301-4                              |    24 | [Open](PDFs/0458-829-8621-B_ZBA_02_01.pdf) |
| AL 301.1                              |    28 | [Open](PDFs/0458-091-8801-A_ZBA_02_01.pdf) |
| AL 1602.0 MO                          |    40 | [Open](PDFs/0458-510-8801-A_ZBA_02_01.pdf) |
| AP Battery Bag with Con‐ necting Cord |    60 | [Open](PDFs/0458-728-8801-A_ZBA_04_01.pdf) |
| AR 1000, 2000, 3000                   |    56 | [Open](PDFs/0458-794-8621-C_ZBA_04_02.pdf) |
| AR 2000 L, 3000 L                     |    64 | [Open](PDFs/0458-820-8602-A_ZBA_02_02.pdf) |

</details>

<details>
<summary><b>🧰 Accessories and other manuals</b> (106 manuals)</summary>

| Model or title                                              | Pages | PDF                                        |
| ----------------------------------------------------------- | ----: | ------------------------------------------ |
| 088                                                         |    62 | [Open](PDFs/L000002313.pdf)                |
| 0572                                                        |    28 | [Open](PDFs/L000012375.pdf)                |
| ABA 100 2 - 17 36 - 53                                      |    54 | [Open](PDFs/0478-195-9945-A_ZBA_01_01.pdf) |
| AFA 100 1-22 Set-up and Operating                           |    68 | [Open](PDFs/0478-195-9925-A_ZBA_01_01.pdf) |
| ALM 030 Gebrauchsanleitung                                  |    70 | [Open](PDFs/00294998.pdf)                  |
| ALS 31.0                                                    |    28 | [Open](PDFs/0458-967-8811-A_ZBA_03_01.pdf) |
| AMB 060.0 AMB 052.0 AMB 048.0 Set-up and Operating          |    28 | [Open](PDFs/0478-907-9950-A_ZBA_03_01.pdf) |
| AMK 056 Gebrauchsanleitung                                  |    36 | [Open](PDFs/00314165.pdf)                  |
| AMK 443.0 STIHL AMK 448.0 Gebrauchsanleitung                |    68 | [Open](PDFs/00313674.pdf)                  |
| ASK 048 ASK 060 2-9 Set-up and Operating                    |    28 | [Open](PDFs/0478-195-9935-A_ZBA_01_01.pdf) |
| ATA 100 2-9 Set-up and Operating                            |    28 | [Open](PDFs/0478-195-9930-A_ZBA_01_01.pdf) |
| Battery Backpack Batería de mochila Sac à dos pour batterie |    44 | [Open](PDFs/0458-736-8821-B_ZBA_01_01.PDF) |
| BF                                                          |    48 | [Open](PDFs/0458-504-8621-A_ZBA_10_02.pdf) |
| BF-MM, BK-MM                                                |    32 | [Open](PDFs/0458-484-8621-A_ZBA_01_01.pdf) |
| BT 45                                                       |    68 | [Open](PDFs/0458-421-8621-B_ZBA_03_01.pdf) |
| BT 121                                                      |    72 | [Open](PDFs/0458-428-8621-A_ZBA_01_01.pdf) |
| BT 130                                                      |    68 | [Open](PDFs/0458-429-8621-A_ZBA_06_01.pdf) |
| BT 131                                                      |    64 | [Open](PDFs/0458-529-8621-B_ZBA_03_01.pdf) |
| BTA 140.0                                                   |    88 | [Open](PDFs/0458-093-8801-A_ZBA_01_01.pdf) |
| CM 6.0                                                      |    28 | [Open](PDFs/0458-083-8801-A_ZBA_02_01.pdf) |
| CM 12.0                                                     |    20 | [Open](PDFs/0458-049-8601-A_ZBA_01_01.pdf) |
| connected Hub, STIHL connected mobile Hub                   |    28 | [Open](PDFs/0458-199-8621-A_ZBA_02_02.pdf) |
| FB 131                                                      |    72 | [Open](PDFs/0458-488-8621-B_ZBA_02_01.pdf) |
| FixCut 31-2                                                 |    48 | [Open](PDFs/0457-363-0126-B_ZBB_02_01.pdf) |
| FKA 160.0                                                   |    88 | [Open](PDFs/0460-005-8800-A_ZBA_01_01.pdf) |
| GS 461                                                      |    88 | [Open](PDFs/0458-761-8621-C_ZBA_01_01.pdf) |
| KB, KW                                                      |    52 | [Open](PDFs/0458-509-8621-A_ZBA_05_01.pdf) |
| KB-MM, KW-MM                                                |    36 | [Open](PDFs/0458-486-8621-B_ZBA_02_01.pdf) |
| KGA 770.0                                                   |    84 | [Open](PDFs/0458-769-8801-A_ZBA_01_01.pdf) |
| KOA 20.0                                                    |    44 | [Open](PDFs/0458-057-8602-A_ZBA_01_01.pdf) |
| KOHLER® Command PRO CV173, CV200, CV224                     |    28 | [Open](PDFs/0478-982-9906-A_ZBA_01_01.pdf) |
| KOHLER® HD Series HD675, HD775, HD950, HD1100               |    28 | [Open](PDFs/0478-982-9905-A_ZBA_01_01.pdf) |
| LC1P65US-1                                                  |    77 | [Open](PDFs/0478-983-9957-A_ZBA_01_01.pdf) |
| MDG 1                                                       |    20 | [Open](PDFs/0458-760-3021-A_ZBA_08_01.pdf) |
| MF-MM                                                       |    32 | [Open](PDFs/0458-483-8621-B_ZBA_01_01.pdf) |
| MM 55                                                       |    68 | [Open](PDFs/0458-469-8621-C_ZBA_05_01.pdf) |
| MM 56                                                       |    60 | [Open](PDFs/0458-489-8621-C_ZBA_02_01.pdf) |
| PS 2000.0                                                   |    56 | [Open](PDFs/0458-014-8802-A_ZBA_03_01.pdf) |
| RB 200                                                      |    60 | [Open](PDFs/0458-690-8621-B_ZBA_03_02.pdf) |
| RB 200.0                                                    |    60 | [Open](PDFs/0458-690-8601-A_ZBA_01_02.pdf) |
| RB 400                                                      |    60 | [Open](PDFs/0458-691-8621-B_ZBA_04_02.pdf) |
| RB 600                                                      |    64 | [Open](PDFs/0458-692-8621-A_ZBA_07_02.pdf) |
| RB 800                                                      |    64 | [Open](PDFs/0458-693-8621-A_ZBA_07_02.pdf) |
| RCA 20.0                                                    |    72 | [Open](PDFs/0458-048-8602-A_ZBA_01_01.pdf) |
| RCA 50.0                                                    |    92 | [Open](PDFs/0458-087-8802-A_ZBA_01_01.pdf) |
| RL-MM                                                       |    28 | [Open](PDFs/0458-482-8621-A_ZBA_01_01.pdf) |
| RLA 240.0                                                   |   100 | [Open](PDFs/0460-670-8811-A_ZBA_01_01.pdf) |
| Scanned Document                                            |    56 | [Open](PDFs/L000012398.pdf)                |
| Scanned Document                                            |    16 | [Open](PDFs/L000012419.pdf)                |
| Scanned Document                                            |    51 | [Open](PDFs/L000012394.pdf)                |
| Scanned Document                                            |    56 | [Open](PDFs/L000012376.pdf)                |
| SE 33                                                       |    36 | [Open](PDFs/0458-889-8621-B_ZBA_01_01.pdf) |
| SE 62                                                       |    48 | [Open](PDFs/0458-659-8621-A_ZBA_07_02.pdf) |
| SE 122                                                      |    44 | [Open](PDFs/0458-649-8621_ZBA_10_02.pdf)   |
| SEA 20.0                                                    |    52 | [Open](PDFs/0458-006-8621-B_ZBA_02_01.pdf) |
| SEA 50.0                                                    |    88 | [Open](PDFs/0458-081-8801-A_ZBA_01_01.pdf) |
| SEA 60.0                                                    |    84 | [Open](PDFs/0458-052-8801-A_ZBA_01_01.pdf) |
| SEA 100.0                                                   |    84 | [Open](PDFs/0458-053-8801-A_ZBA_01_01.pdf) |
| SFA 120.0                                                   |   104 | [Open](PDFs/0460-000-8800-A_ZBA_02_01.pdf) |
| SG 10                                                       |    26 | [Open](PDFs/L000014699.pdf)                |
| SG 11, SG 11 PLUS                                           |    24 | [Open](PDFs/0458-596-8621-C_ZBA_02_01.pdf) |
| SG 20                                                       |    28 | [Open](PDFs/0458-408-8621-B_ZBA_01_01.pdf) |
| SG 31                                                       |    36 | [Open](PDFs/0458-595-8621-C_ZBA_01_01.pdf) |
| SG 51, 71                                                   |    36 | [Open](PDFs/0458-597-8621-B_ZBA_02_01.pdf) |
| SGA 30.0                                                    |    72 | [Open](PDFs/0458-079-8601-A_ZBA_01_01.pdf) |
| SGA 60.0                                                    |    68 | [Open](PDFs/0458-076-8601-A_ZBA_04_01.pdf) |
| SGA 85                                                      |    60 | [Open](PDFs/0458-600-8621-B_ZBA_02_01.pdf) |
| SGA 85.0                                                    |    68 | [Open](PDFs/0458-600-8601-A_ZBA_02_01.pdf) |
| SHA 56                                                      |    56 | [Open](PDFs/0458-828-8621-B_ZBA_02_01.pdf) |
| SHA 140.0                                                   |    56 | [Open](PDFs/0458-045-8601-A_ZBA_04_01.pdf) |
| SL 100                                                      |    20 | [Open](PDFs/0458-900-8621-A_ZBA_08_01.pdf) |
| SR 200                                                      |    76 | [Open](PDFs/0458-457-8621-E_ZBA_02_01.pdf) |
| SR 420                                                      |    86 | [Open](PDFs/L000014700.pdf)                |
| SR 430, 450                                                 |    92 | [Open](PDFs/0458-454-8621-I_ZBA_02_01.pdf) |
| STIHL                                                       |     2 | [Open](PDFs/0457-371-0041-A_ZBB_04_01.pdf) |
| TPA 20.0                                                    |    68 | [Open](PDFs/0458-097-8801-A_ZBA_01_01.pdf) |
| Untitled (0456-702-0014)                                    |   326 | [Open](PDFs/0456-702-0014_ZBF_04_01.pdf)   |
| Untitled (0478-194-3000-B)                                  |    44 | [Open](PDFs/0478-194-3000-B_ZBA_01_01.pdf) |
| Untitled (0478-194-3005-B)                                  |    44 | [Open](PDFs/0478-194-3005-B_ZBA_01_01.pdf) |
| Untitled (0478-194-3010-A)                                  |    56 | [Open](PDFs/0478-194-3010-A_ZBA_01_01.pdf) |
| Untitled (0478-194-3015-A)                                  |    60 | [Open](PDFs/0478-194-3015-A_ZBA_01_01.pdf) |
| Untitled (0478-194-3020-B)                                  |    60 | [Open](PDFs/0478-194-3020-B_ZBA_01_01.pdf) |
| Untitled (0478-195-8600-A)                                  |   116 | [Open](PDFs/0478-195-8600-A_ZBA_01_01.pdf) |
| Untitled (0478-195-9900-A)                                  |   120 | [Open](PDFs/0478-195-9900-A_ZBA_01_01.pdf) |
| Untitled (0478-195-9915-A)                                  |    24 | [Open](PDFs/0478-195-9915-A_ZBA_01_01.pdf) |
| Untitled (0478-195-9940-A)                                  |    44 | [Open](PDFs/0478-195-9940-A_ZBA_01_01.pdf) |
| Untitled (0478-907-9932-A)                                  |    32 | [Open](PDFs/0478-907-9932-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9934-A)                                  |    32 | [Open](PDFs/0478-907-9934-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9935-A)                                  |    44 | [Open](PDFs/0478-907-9935-A_ZBA_03_01.pdf) |
| Untitled (0478-907-9936-A)                                  |    32 | [Open](PDFs/0478-907-9936-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9937-A)                                  |    32 | [Open](PDFs/0478-907-9937-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9938-A)                                  |    32 | [Open](PDFs/0478-907-9938-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9939-A)                                  |    32 | [Open](PDFs/0478-907-9939-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9940-A)                                  |    24 | [Open](PDFs/0478-907-9940-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9941-A)                                  |    32 | [Open](PDFs/0478-907-9941-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9942-A)                                  |    24 | [Open](PDFs/0478-907-9942-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9943-A)                                  |    24 | [Open](PDFs/0478-907-9943-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9944-A)                                  |    32 | [Open](PDFs/0478-907-9944-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9945-A)                                  |    32 | [Open](PDFs/0478-907-9945-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9947-A)                                  |    32 | [Open](PDFs/0478-907-9947-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9948-A)                                  |    24 | [Open](PDFs/0478-907-9948-A_ZBA_02_01.pdf) |
| Untitled (0478-907-9949-A)                                  |    24 | [Open](PDFs/0478-907-9949-A_ZBA_02_01.pdf) |
| Untitled (L000014701)                                       |   102 | [Open](PDFs/L000014701.pdf)                |
| WP 300.0, 600.0, 900.0                                      |    44 | [Open](PDFs/0478-701-8602-A_ZBA_03_01.pdf) |
| WP 300.0, 600.0, 900.0                                      |    64 | [Open](PDFs/0478-701-8800-A_ZBA_01_01.pdf) |
| WSA 40.0                                                    |    52 | [Open](PDFs/0458-078-8601-A_ZBA_01_01.pdf) |

</details>

## 🙌 Get involved

Found a missing or broken file? [Open an issue](https://github.com/PrajwalKoirala638/stihlusa-com-documentation/issues). If this library helped you, ⭐ the repository and share it with someone who could use it.

**Happy reading, and work safely!** 🌲
