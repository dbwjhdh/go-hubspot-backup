package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"runtime"
	"strings"
	"time"

	"github.com/belong-inc/go-hubspot"
	"github.com/fatih/color"
)

func startBackup(config Config) {
	backupContacts(config.Backup.HAPPTOKEN)
}

func backupContacts(happtoken string) {
	contactID := getContacts(happtoken)
	var headers []string
	var values [][]string
	var contact *hubspot.Contact

	switch runtime.GOOS {
	case "windows":
		color.Yellow("\r\033[33;1mBacking up contacts...\033[0m\n")
	default:
		fmt.Printf("\r\033[33;1mBacking up contacts...\033[0m\n")
	}

	start := time.Now()

	// Initialize hubspot client
	client, _ := hubspot.NewClient(hubspot.SetPrivateAppToken(happtoken))

	for _, id := range contactID {
		var result []string

		res, err := client.CRM.Contact.Get(id, &hubspot.Contact{}, nil)
		if err != nil {
			fmt.Printf("\033[31;1mError: %v \033[0m\n", err)
			return
		}
		var ok bool
		contact, ok = res.Properties.(*hubspot.Contact)
		if !ok {
			return
		}

		v := reflect.ValueOf(contact)
		if v.Kind() == reflect.Ptr && !v.IsNil() {
			v = v.Elem()
		}

		for i := 0; i < v.NumField(); i++ {
			field := v.Field(i)

			for field.Kind() == reflect.Ptr && !field.IsNil() {
				field = field.Elem()
			}

			result = append(result, fmt.Sprintf("%v", field.Interface()))
			//fmt.Println(reflect.ValueOf(field))
		}
		fmt.Println(contact.Address)
		values = append(values, result)

	}
	t := reflect.TypeOf(*contact)

	for i := 0; i < t.NumField(); i++ {
		headers = append(headers, t.Field(i).Name)
	}
	writeCSV(headers, values, "contacts")
	elapsed := time.Since(start)
	seconds := elapsed.Seconds()

	switch runtime.GOOS {
	case "windows":
		color.Green("\r\033[33;1mBacked up %v contacts in %.2f seconds\033[0m\n", len(values), seconds)
	default:
		fmt.Printf("\r\033[33;1mBacked up %v contacts in %.2f seconds\033[0m\n", len(values), seconds)
	}
}

func getContacts(happtoken string) []string {
	var contactID []string

	switch runtime.GOOS {
	case "windows":
		color.Yellow("\r\033[33;1mCollecting contacts...\033[0m\n")
	default:
		fmt.Printf("\r\033[33;1mCollecting contacts...\033[0m\n")
	}

	// Create the Bearer
	bearerToken := "Bearer " + strings.TrimSpace(happtoken)

	// Create an HTTP client
	client := &http.Client{}
	count := 0
	var next map[string]interface{}
	start := time.Now()
	for {

		var url string
		var results map[string]interface{}
		if count == 0 {
			url = "https://api.hubapi.com/crm/v3/objects/contacts?limit=100"
			//TODO
			count = 1
		} else {
			url = fmt.Sprintf("https://api.hubapi.com/crm/v3/objects/contacts?limit=100&after=%v", next["after"].(string))
			next = nil
		}

		// Create a request
		req, err := http.NewRequest("GET", strings.TrimSpace(url), nil)

		if err != nil {
			fmt.Println(err)
		}

		// Set the header
		req.Header = http.Header{
			"Content-Type":  {"application/json"},
			"Authorization": {bearerToken},
		}

		// Send the request
		resp, err := client.Do(req)

		if err != nil {
			fmt.Println(err)
		}

		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)

		if resp.StatusCode > 299 {
			// TODO: Error handling
			fmt.Printf("\033[31;1mError: %v %v \033[0m\n", resp.StatusCode, http.StatusText(resp.StatusCode))
		} else {
			// continue
			err = json.Unmarshal(body, &results) // put json body response into map of strings to empty interfaces

			if err != nil {
				panic(err)
			}

			extractIDs(results, &contactID)

			paging, ok := results["paging"].(map[string]interface{})
			if ok {
				var ok bool
				next, ok = paging["next"].(map[string]interface{})
				paging = nil

				if !ok {
					//TODO: Error handling
					break
				}
				if next == nil {
					break
				}
			} else {
				break
				//TODO: Error handling
			}
			break
		}
	}
	elapsed := time.Since(start)
	seconds := elapsed.Seconds()

	switch runtime.GOOS {
	case "windows":
		color.Green("\r\033[33;1mCollected %v contacts in %.2f seconds\033[0m\n", len(contactID), seconds)
	default:
		fmt.Printf("\r\033[33;1mCollected %v contacts in %.2f seconds\033[0m\n", len(contactID), seconds)
	}
	return contactID
}

func writeCSV(headers []string, values [][]string, endpoint string) {
	var folderpath string

	if isDocker() == true {
		// create folder
		folderpath = "/hubspot-backup/" + time.Now().Format("2006-01-02") + "/" + endpoint
	} else {
		// create folder
		folderpath = "hubspot-backup/" + time.Now().Format("2006-01-02") + "/" + endpoint
	}
	os.MkdirAll(folderpath, 0700)

	file, err := os.Create(folderpath + "/" + endpoint + ".csv")
	if err != nil {
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)

	defer writer.Flush()

	writer.Write(headers)

	writer.WriteAll(values)

}
func extractIDs(data interface{}, ids *[]string) {
	switch v := data.(type) {

	case map[string]interface{}:
		for key, value := range v {
			if key == "id" {
				if strVal, ok := value.(string); ok {
					*ids = append(*ids, strVal)
				}
			} else {
				// Recurse into nested structures
				extractIDs(value, ids)
			}
		}

	case []interface{}:
		for _, item := range v {
			extractIDs(item, ids)
		}
	}
}
