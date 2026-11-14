package cores

import (
	"encoding/xml"
)

type mavenMetadata struct {
	Versioning struct {
		Latest   string   `xml:"latest"`
		Release  string   `xml:"release"`
		Versions []string `xml:"versions>version"`
	} `xml:"versioning"`
}

func parseMavenMetadata(data []byte) (mavenMetadata, error) {
	var meta mavenMetadata
	err := xml.Unmarshal(data, &meta)
	return meta, err
}
