# ChiralCarbonAuth

ChiralCarbonAuth is a molecular authentication service for chiral carbon recognition, rewritten from [cinit/NeoAuthBotPlugin](https://github.com/cinit/NeoAuthBotPlugin). It randomly selects small molecules from the PubChem database, renders their structures on a web interface, and generates chiral carbon identification quiz questions.

## Features

* Randomly selects a small molecule from the PubChem SDF dataset.
* Serves a web interface to render molecular structures.
* Generates quiz questions for chiral carbon recognition.

## Project Layout

* `cmd/server`: HTTP server entrypoint
* `cmd/build-index`: basic index generator
* `cmd/build-index-resume`: index generator with resume support
* `internal/app`: shared molecular parsing, rendering, and chiral logic

## Prerequisites

* Go 1.x installed.
* `.sdf` file downloaded from PubChem.
* Sufficient disk space for large SDF files (5-10 GB recommended for testing).

## 1. Download SDF Data

Download SDF files from the official PubChem FTP:

```
https://ftp.ncbi.nlm.nih.gov/pubchem/Compound/CURRENT-Full/SDF/
```

For example, download `Compound_156500001_157000000.sdf`.

## 2. Filter molecules with fewer than 5 regions (recommended)

```bash
go run ./cmd/filter-sdf Compound_156500001_157000000.sdf Compound_filtered.sdf
```

The output `Compound_filtered.sdf` removes molecules whose rendered grid (AutoGrid) has fewer than 5 cells.

## 3. Generate the Index File

Run the basic generator (Go version applies the same chirality filters):

```bash
go run ./cmd/build-index Compound_filtered.sdf Compound_filtered.index
```

If you need resume/timeout support:

```bash
go run ./cmd/build-index-resume Compound_filtered.sdf Compound_filtered.index
```

You can also build binaries first:

```bash
go build -o build_index ./cmd/build-index
go build -o build_index_resume ./cmd/build-index-resume
```

> Note: `build_index.py` writes an offset for every molecule with no chirality/region filtering, so the index line count will be larger. Use the Go builders above if you want counts consistent with the filtering logic.
## 4. Update Source Configuration

Open `internal/app/handler.go` and locate:

```go
mol, err = pickRandomMoleculeFromIndexed("Compound_156500001_157000000.sdf", "Compound_156500001_157000000.index")
```

Replace the file names with your own `.sdf` and `.index` files.

## 5. Change the Port (Optional)

Open `cmd/server/main.go` and modify:

```go
http.ListenAndServe(":8080", nil)
```

Change `8080` to the desired port, e.g., `:27419`.

## 6. Remove Asterisk Prompts (Optional)

To remove the asterisk prompts in the web UI, edit the rendering logic in `internal/app/render_molecule.go`.

## 7. Run the Project

Run the server directly:

```bash
go run ./cmd/server
```

Or build and run the binary:

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o startAuth ./cmd/server
./startAuth
```

## 8. Access the Web Interface

Open your browser and navigate to:

```
http://127.0.0.1:8080
```

## Notes

* Ensure the `.sdf` and `.index` files are in the correct paths or use absolute paths.
* SDF files can be very large; consider using a subset for testing.
* Open the chosen port when deploying to a server.
