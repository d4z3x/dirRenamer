package main

import (
	"fmt"
	"log"
	"regexp"
	"strings"
)

// Common keywords found in movie directory names that should be removed
var cleanKeywords = []string{
	// Quality indicators
	"2160p", "1080p", "720p", "480p", "360p",
	"4k", "uhd", "hd", "fullhd", "hdrip",

	// Source types
	"bluray", "blu-ray", "brrip", "bdrip", "dvdrip", "dvdscr",
	"webrip", "web-dl", "webdl", "hdtv", "hdcam", "cam", "ts", "tc",

	// Codecs and formats
	"x264", "x265", "h264", "h265", "hevc", "xvid", "divx",
	"avc", "10bit", "8bit",

	// Audio
	"aac", "ac3", "dts", "atmos", "truehd", "dd5.1", "dd5", "mp3",

	// Release info
	"proper", "repack", "repacked", "limited", "extended",
	"unrated", "rated", "directors.cut", "theatrical", "imax",

	// Groups and tags
	"multi", "dual", "audio", "subs", "internal", "readnfo",
	"bestdivx", "nedivx", "rarbg", "yts", "yify",

	// Misc
	"sample", "proof", "trailer", "extras",
}

// MovieInfo represents extracted information about a movie
type MovieInfo struct {
	OriginalName string
	CleanName    string
	Year         string
	Confidence   int // 0-100 confidence score
}

// ExtractMovieInfo extracts movie information from a directory name
func ExtractMovieInfo(dirName string) *MovieInfo {
	info := &MovieInfo{
		OriginalName: dirName,
	}

	// Start with the directory name
	cleaned := dirName

	// Remove backslashes and normalize separators
	cleaned = strings.ReplaceAll(cleaned, "\\", "")
	cleaned = strings.ReplaceAll(cleaned, "_", " ")
	cleaned = strings.ReplaceAll(cleaned, ".", " ")

	// Convert to lowercase for processing
	cleaned = strings.ToLower(strings.TrimSpace(cleaned))

	// Try to extract year first (helps with parsing)
	yearRegex := regexp.MustCompile(`[\[\(\{]?(\d{4})[\]\)\}]?`)
	if matches := yearRegex.FindStringSubmatch(cleaned); len(matches) > 1 {
		info.Year = matches[1]
		// Remove the year and surrounding brackets from the string
		cleaned = yearRegex.ReplaceAllString(cleaned, "")
		info.Confidence += 30
	}

	// Remove quality indicators and release info
	for _, keyword := range cleanKeywords {
		// Case-insensitive replacement
		cleaned = strings.ReplaceAll(cleaned, strings.ToLower(keyword), " ")
	}

	// Remove common patterns like [1080p], (BluRay), etc.
	bracketRegex := regexp.MustCompile(`[\[\(\{][^\]\)\}]*[\]\)\}]`)
	cleaned = bracketRegex.ReplaceAllString(cleaned, " ")

	// Remove multiple spaces and trim
	spaceRegex := regexp.MustCompile(`\s+`)
	cleaned = spaceRegex.ReplaceAllString(cleaned, " ")
	cleaned = strings.TrimSpace(cleaned)

	// Title case the result
	info.CleanName = strings.Title(cleaned)

	// Calculate confidence score
	if info.Year != "" {
		info.Confidence += 30
	}
	if len(info.CleanName) > 0 {
		info.Confidence += 20
	}
	if !strings.Contains(strings.ToLower(info.OriginalName), "sample") {
		info.Confidence += 20
	}

	return info
}

// ValidateMovieName checks if a movie name is valid
func ValidateMovieName(name string) bool {
	if name == "" {
		return false
	}

	// Check minimum length
	if len(strings.TrimSpace(name)) < 2 {
		return false
	}

	// Check if it's not just numbers or special characters
	alphaRegex := regexp.MustCompile(`[a-zA-Z]`)
	if !alphaRegex.MatchString(name) {
		return false
	}

	return true
}

// FormatMovieName formats a movie name with year in standard format
func FormatMovieName(title, year string) string {
	title = strings.TrimSpace(title)
	year = strings.TrimSpace(year)

	if title == "" {
		return ""
	}

	if year != "" {
		return fmt.Sprintf("%s (%s)", title, year)
	}

	return title
}

// CleanupMovieName performs aggressive cleanup on movie names
func CleanupMovieName(name string, apiClient *OmdbClient) (string, error) {
	log.Printf("Cleaning directory name: %s", name)

	// Extract movie info from the directory name
	info := ExtractMovieInfo(name)

	if !ValidateMovieName(info.CleanName) {
		return "", fmt.Errorf("invalid movie name extracted: %s", info.CleanName)
	}

	log.Printf("Extracted - Name: %s, Year: %s, Confidence: %d%%",
		info.CleanName, info.Year, info.Confidence)

	// Try to find the movie in OMDB
	var result *OmdbResponse
	var err error

	// First try with year if we have it
	if info.Year != "" {
		result, err = apiClient.SearchMovieWithYear(info.CleanName, info.Year)
		if err == nil {
			log.Printf("Found movie: %s (%s)", result.Title, result.Year)
			return FormatMovieName(result.Title, result.Year), nil
		}
		log.Printf("Search with year failed: %v", err)
	}

	// Try without year
	result, err = apiClient.SearchMovie(info.CleanName)
	if err != nil {
		log.Printf("API search failed: %v", err)
		// Return formatted name with extracted info as fallback
		if info.Year != "" {
			return FormatMovieName(info.CleanName, info.Year), nil
		}
		return info.CleanName, nil
	}

	log.Printf("Found movie: %s (%s)", result.Title, result.Year)
	return FormatMovieName(result.Title, result.Year), nil
}
