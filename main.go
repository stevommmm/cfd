package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/cloudflare/cloudflare-go/v5"
	"github.com/cloudflare/cloudflare-go/v5/dns"
	"github.com/cloudflare/cloudflare-go/v5/option"
	"github.com/cloudflare/cloudflare-go/v5/zones"

	"github.com/syncthing/syncthing/lib/upnp"
)

func external_ip() string {
	for range 10 {
		for _, natdev := range upnp.Discover(context.Background(), time.Second, 3*time.Second) {
			extip, err := natdev.GetExternalIPv4Address(context.Background())
			if err != nil {
				log.Println(err)
				continue
			}
			return extip.String()
		}
		time.Sleep(33 * time.Second)
	}
	return ""
}

func main() {
	cliToken := flag.String("token", "", "Cloudflare token")
	cliZone := flag.String("zone", "", "Cloudflare zone name")
	cliRecord := flag.String("record", "", "Cloudflare record name")
	flag.Parse()

	myip := external_ip()
	if myip == "" {
		log.Fatal("Could not figure out external IP from UPNP")
	}

	client := cloudflare.NewClient(
		option.WithAPIToken(*cliToken), // defaults to os.LookupEnv("CLOUDFLARE_API_TOKEN")
	)
	ctx := context.Background()
	var zone_id string
	var record_id string

	zones, err := client.Zones.List(ctx, zones.ZoneListParams{Name: cloudflare.F(*cliZone)})
	if err != nil {
		log.Fatal(err)
	}
	for _, zone := range zones.Result {
		zone_id = zone.ID
	}
	if zone_id == "" {
		log.Fatal("Could not find zone ID from given filters.")
	}

	records, err := client.DNS.Records.List(ctx, dns.RecordListParams{
		ZoneID: cloudflare.F(zone_id),
		Name: cloudflare.F(dns.RecordListParamsName{
			Exact: cloudflare.F(*cliRecord),
		}),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, record := range records.Result {
		record_id = record.ID
	}
	if record_id == "" {
		log.Fatal("Could not find record ID from given filters.")
	}

	rr, err := client.DNS.Records.Update(ctx, record_id, dns.RecordUpdateParams{
		ZoneID: cloudflare.F(zone_id),
		Body: dns.ARecordParam{
			Name:    cloudflare.F(*cliRecord),
			TTL:     cloudflare.F(dns.TTL(3600)),
			Type:    cloudflare.F(dns.ARecordTypeA),
			Content: cloudflare.F(myip),
			Proxied: cloudflare.F(false),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("%#v\n", rr)
}
