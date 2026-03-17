package utils

import (
	"encoding/json"
	"log"
	"net/http"
)

/*err := json.NewDecoder(r.Body).Decode(payload)
if err != nil {
	log.Fatal(err)
}*/

func JsonParser(r http.Request, payload any) error {
	err := json.NewDecoder(r.Body).Decode(payload)
	if err != nil {
		log.Fatal(err)
	}
}
