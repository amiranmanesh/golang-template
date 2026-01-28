package geoip

import (
	"log"

	"github.com/oschwald/geoip2-golang"
)

var (
	AsnDB *geoip2.Reader
)

func InitGeoIP() func() {
	var err error
	AsnDB, err = geoip2.Open("./static/geoip/GeoLite2-ASN.mmdb")
	if err != nil {
		log.Printf("failed to open asn db: %v", err)
	}

	return func() {
		if AsnDB != nil {
			AsnDB.Close()
		}
		log.Println("GeoIP databases closed successfully")
	}
}
