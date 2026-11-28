package main

import (
	"regexp"
	"strings"
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)

func cleanANSI(s string) string { return ansiRE.ReplaceAllString(s, "") }

type ansiStreamCleaner struct{ pending string }

func newANSIStreamCleaner() *ansiStreamCleaner { return &ansiStreamCleaner{} }

func (c *ansiStreamCleaner) Filter(s string) string {
	c.pending += s
	var out strings.Builder
	for len(c.pending) > 0 {
		if c.pending[0] != 0x1b {
			idx := strings.IndexByte(c.pending, 0x1b)
			if idx < 0 {
				out.WriteString(c.pending)
				c.pending = ""
				break
			}
			out.WriteString(c.pending[:idx])
			c.pending = c.pending[idx:]
		}
		if len(c.pending) < 2 {
			break
		}
		if c.pending[1] == '[' {
			end := -1
			for i := 2; i < len(c.pending); i++ {
				if c.pending[i] >= 0x40 && c.pending[i] <= 0x7e {
					end = i
					break
				}
			}
			if end < 0 {
				break
			}
			c.pending = c.pending[end+1:]
			continue
		}
		if c.pending[1] == ']' {
			end := -1
			for i := 2; i < len(c.pending); i++ {
				if c.pending[i] == 0x07 {
					end = i + 1
					break
				}
				if c.pending[i] == 0x1b && i+1 < len(c.pending) && c.pending[i+1] == '\\' {
					end = i + 2
					break
				}
			}
			if end < 0 {
				break
			}
			c.pending = c.pending[end:]
			continue
		}
		if c.pending[1] >= 0x20 && c.pending[1] <= 0x2f {
			i := 2
			for i < len(c.pending) && c.pending[i] >= 0x20 && c.pending[i] <= 0x2f {
				i++
			}
			if i >= len(c.pending) {
				break
			}
			c.pending = c.pending[i+1:]
			continue
		}
		if len(c.pending) < 3 {
			break
		}
		c.pending = c.pending[2:]
	}
	return out.String()
}

func (c *ansiStreamCleaner) Flush(s string) string {
	result := c.Filter(s)
	c.pending = ""
	return result
}
