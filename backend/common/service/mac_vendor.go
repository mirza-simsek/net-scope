package service

import (
	"bufio"
	_ "embed"
	"strings"
)

//go:embed data/oui.tsv
var ouiData string

var ouiVendors = parseOUIData(ouiData)

func parseOUIData(data string) map[string]string {
	vendors := make(map[string]string, 40000)

	scanner := bufio.NewScanner(strings.NewReader(data))
	for scanner.Scan() {
		prefix, org, found := strings.Cut(scanner.Text(), "\t")
		if !found {
			continue
		}
		vendors[prefix] = org
	}

	return vendors
}

func lookupMACVendor(macAddress string) string {
	normalized := strings.ToUpper(strings.NewReplacer(":", "", "-", "").Replace(macAddress))
	if len(normalized) < 6 {
		return ""
	}

	return ouiVendors[normalized[:6]]
}
