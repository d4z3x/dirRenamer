# Movie Directory Renamer

A powerful Go tool that automatically renames movie directories to a standardized format by comparing with released movie data from the OMDB API.

## Features

- **Smart Movie Detection**: Automatically extracts movie names and years from messy directory names
- **OMDB API Integration**: Validates and retrieves accurate movie information from OMDB
- **Intelligent Cleaning**: Removes quality tags, release group names, codecs, and other noise
- **API Caching**: Built-in caching to avoid redundant API calls (24-hour cache)
- **Dry Run Mode**: Preview changes before applying them (enabled by default)
- **Thread-Safe**: Safe concurrent API access with proper synchronization
- **Comprehensive Error Handling**: Graceful error handling with detailed logging
- **Configurable**: Command-line flags for customization

## Installation

### Prerequisites

- Go 1.16 or later
- OMDB API key (free at [http://www.omdbapi.com](http://www.omdbapi.com))

### Building

```bash
# Clone the repository
git clone https://github.com/d4z3x/dirRenamer
cd dirRenamer

# Build for your platform
go build -o dirRenamer .

# Or use the provided Linux build script
./makeLinux
```

## Setup

1. Get your free API key from [http://www.omdbapi.com](http://www.omdbapi.com)

2. Set the environment variable:
```bash
export OMNIAPIKEY="your_api_key_here"
```

3. Add to your shell profile (`.bashrc`, `.zshrc`, etc.) to make it permanent:
```bash
echo 'export OMNIAPIKEY="your_api_key_here"' >> ~/.bashrc
```

## Usage

### Basic Usage

By default, the program runs in **dry-run mode** (safe, no changes made):

```bash
./dirRenamer
```

### Command-Line Options

| Flag | Default | Description |
|------|---------|-------------|
| `-dryrun` | `true` | Display results only without making changes |
| `-verbose` | `false` | Enable verbose logging |
| `-yes` | `false` | Skip confirmation prompt in dry-run mode |
| `-dir` | `.` | Target directory to process |

### Examples

**Preview changes (safe dry run):**
```bash
./dirRenamer
```

**Actually rename directories:**
```bash
./dirRenamer -dryrun=false
```

**Process a specific directory:**
```bash
./dirRenamer -dir=/path/to/movies
```

**Verbose output with auto-confirm:**
```bash
./dirRenamer -verbose -yes
```

## How It Works

### 1. Directory Name Parsing

The tool recognizes and removes common patterns:

- **Quality indicators**: 720p, 1080p, 2160p, 4K, UHD, etc.
- **Source types**: BluRay, WEB-DL, DVDRip, HDTV, etc.
- **Codecs**: x264, x265, HEVC, XviD, etc.
- **Audio formats**: AAC, AC3, DTS, Atmos, etc.
- **Release info**: PROPER, REPACK, EXTENDED, UNRATED, etc.
- **Release groups**: RARBG, YTS, YIFY, etc.

### 2. Movie Information Extraction

Example transformations:

```
The.Matrix.1999.1080p.BluRay.x264-GROUP
→ The Matrix (1999)

Inception (2010) [1080p] BluRay x265
→ Inception (2010)

the_dark_knight_2008_720p_brrip_x264_yify
→ The Dark Knight (2008)

Fight.Club.1999.REMASTERED.1080p.BluRay.x264
→ Fight Club (1999)
```

### 3. API Validation

- Queries OMDB API for accurate movie title and year
- Falls back to cleaned extracted name if API lookup fails
- Caches results to minimize API calls
- Handles rate limiting gracefully

### 4. Smart Renaming

- Checks if directory is already in correct format
- Verifies target directory doesn't already exist
- Provides detailed before/after preview
- Only renames when explicitly approved (unless `-dryrun=false`)

## Directory Handling

### Ignored Directories

Directories starting with these prefixes are automatically skipped:
- `.` (hidden directories)
- `!` (marked directories)

### Output Format

Standard format: `Movie Title (YYYY)`

Example:
```
From: The.Shawshank.Redemption.1994.1080p.BluRay.x264
To:   The Shawshank Redemption (1994)
```

## Architecture

The codebase is organized into modular components:

```
dirRenamer/
├── main.go      # Main entry point and orchestration
├── api.go       # OMDB API client with caching
├── cleaner.go   # Movie name extraction and cleaning
├── config.go    # Configuration management
├── go.mod       # Go module definition
└── README.md    # This file
```

### Key Components

- **OmdbClient**: Thread-safe API client with built-in caching
- **MovieInfo**: Structured movie information extraction
- **Config**: Centralized configuration management
- **Smart Cleanup**: Multi-pass cleaning with confidence scoring

## Error Handling

The tool handles various error scenarios gracefully:

- Missing API key → Clear error message with instructions
- API failures → Falls back to extracted name
- Network timeouts → 10-second timeout with proper error messages
- Directory conflicts → Warns if target already exists
- Invalid names → Skips with explanation

## Performance Features

- **API Response Caching**: 24-hour cache reduces API calls
- **Concurrent Safety**: Thread-safe cache with RWMutex
- **Timeout Protection**: 10-second API timeout prevents hanging
- **Efficient Processing**: Skips already-formatted directories

## Best Practices

1. **Always test in dry-run mode first** on a small set of directories
2. **Back up your data** before running with `-dryrun=false`
3. **Check the summary** to ensure expected number of renames
4. **Use `-verbose`** to debug unexpected behavior
5. **Organize directories** by placing similar releases together

## Troubleshooting

### "OMNIAPIKEY not set in env"
Set your API key as shown in the Setup section.

### "API request failed"
- Check your internet connection
- Verify your API key is valid
- Check OMDB API status

### "Target directory already exists"
A directory with the new name already exists. Check for duplicates.

### Movies not found
- The movie might not be in OMDB database
- Try manually cleaning the directory name for better results
- Check verbose output to see what name was searched

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## License

This project is open source. Please check the repository for license details.

## Credits

- Movie data provided by [OMDB API](http://www.omdbapi.com)
- Built with Go
