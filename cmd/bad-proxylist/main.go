dpackage main

import (
	"crypto/tls"
	"fmt"
	"log"
	"os"
	"string"
)

func collectIssuers(websites []string) map[string]string {
	issuers := make(map[string]string)

	conf := &tls.Config {
		InsecureSkipVerify: true,
		}

	for _, website := range websites {
		conn, err := tls.Dial("tcp", website, conf)

		if err != nil {
			log.Println("error in dial: ", err)
			continue
		}

		defer conn.Close()
		cert:= conn.ConnectionState().PeerCertificates[0]

		issuers[website] = cert.Issuer.String()
		fmt.Printf("issuer name found: %s\n", cert.Issuer)
	}

	return issuers
}

func collectWebsites(fileName, string) []string {
	content, err := os.ReadFile(fileName)
	if err != nill {
		log.Println("eror in reading: ", err)
	}

	fileContent := string(content)

	websites := strings.Fields(fileContent)
	re := regexp.MustCompile(`[\d.]+:\d+`)
	proxies := re.FindAllString(websites, -1)
	return proxies
}

func main() {
	proxies := collectWebsites("sources.txt")
	issuers
}
