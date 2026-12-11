package main

import (
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

// windowsPathBudget is the longest full path MooFetch writes on Windows. The
// classic limit is 260 characters (MAX_PATH); the rest is left for the
// ".moofetch.part" temporary suffix and for tools that count a trailing NUL.
const windowsPathBudget = 240

// partSuffix is appended to the file while it downloads (see plugins/moodle).
const partSuffix = ".moofetch.part"

const (
	// minDirRunes and maxDirRunes bound the length a long folder name is cut to.
	minDirRunes = 8
	maxDirRunes = 80
	// fileReserve is kept free for the file name when sharing the budget between
	// folders.
	fileReserve = 40
	// maxKeptExt is the longest extension treated as such when numbering a name.
	maxKeptExt = 16
)

// pathGOOS is the OS the path rules follow; tests change it.
var pathGOOS = runtime.GOOS

// fitPath shortens subDir (slash separated) and fileName so that
// outputDir/subDir/fileName stays within the Windows path budget. On other
// systems nothing changes. The second result is the (possibly shortened) file
// name.
//
// Each folder is cut looking only at outputDir and the folders above it, never
// at what it holds: every file of a course or section lands in the same folder.
func fitPath(goos, outputDir, subDir, fileName string) (string, string) {
	if goos != "windows" {
		return subDir, fileName
	}
	segs := splitSegments(subDir)
	room := windowsPathBudget - baseLen(outputDir) - 1 - len(partSuffix) - fileReserve
	for i, seg := range segs {
		limit := min(max(room*2/3, minDirRunes), maxDirRunes)
		if utf8.RuneCountInString(seg) > limit {
			segs[i] = trimEnds(cutRunes(seg, limit))
		}
		room -= utf8.RuneCountInString(segs[i]) + 1
	}
	sub := ""
	if len(segs) > 0 {
		sub = strings.Join(segs, "/") + "/"
	}
	limit := fileRoom(goos, outputDir, sub)
	for utf8.RuneCountInString(fileName) > limit && utf8.RuneCountInString(stem(fileName)) > 1 {
		fileName = shortenStem(fileName)
	}
	return sub, fileName
}

// fileRoom is the longest file name, in characters, that fits in subDir without
// leaving the Windows path budget; 0 means there is no limit.
func fileRoom(goos, outputDir, subDir string) int {
	if goos != "windows" {
		return 0
	}
	n := windowsPathBudget - baseLen(outputDir) - 1 - len(partSuffix)
	for _, s := range splitSegments(subDir) {
		n -= utf8.RuneCountInString(s) + 1
	}
	return max(n, 1)
}

// baseLen is the length of the absolute output directory.
func baseLen(outputDir string) int {
	if abs, err := filepath.Abs(outputDir); err == nil {
		outputDir = abs
	}
	return utf8.RuneCountInString(outputDir)
}

func splitSegments(subDir string) []string {
	return strings.FieldsFunc(subDir, func(r rune) bool { return r == '/' || r == '\\' })
}

func cutRunes(s string, n int) string {
	r := []rune(s)
	if n >= len(r) {
		return s
	}
	return string(r[:max(n, 1)])
}

func trimEnds(s string) string {
	if s = strings.Trim(s, ". "); s == "" {
		return "_"
	}
	return s
}

func stem(name string) string { return strings.TrimSuffix(name, filepath.Ext(name)) }

// shortenStem cuts one rune off the file name before its extension.
func shortenStem(name string) string {
	ext := filepath.Ext(name)
	return trimEnds(cutRunes(stem(name), utf8.RuneCountInString(stem(name))-1)) + ext
}
