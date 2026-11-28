package main

import "regexp"

var ansiRE = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)

func cleanANSI(s string) string { return ansiRE.ReplaceAllString(s, "") }
