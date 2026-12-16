package dodotest

import (
	"crypto/hmac"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const WebhookKey = "whsec_MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="

//go:embed testdata/events/*.json
var events embed.FS

func Sign(key, id string, ts time.Time, body []byte) http.Header {
	secret, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(key, "whsec_"))
	if err != nil {
		fail("dodotest: bad webhook key: " + err.Error())
	}
	stamp := strconv.FormatInt(ts.Unix(), 10)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(id + "." + stamp + "."))
	mac.Write(body)
	h := http.Header{}
	h.Set("Webhook-Id", id)
	h.Set("Webhook-Timestamp", stamp)
	h.Set("Webhook-Signature", "v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil)))

	return h
}

func Event(typ, subscriptionID, customerID string, metadata map[string]string) []byte {
	raw, err := events.ReadFile("testdata/events/" + typ + ".json")
	if err != nil {
		fail("dodotest: no fixture for " + typ + "; use EventRaw")
	}
	var ev map[string]any
	if err := json.Unmarshal(raw, &ev); err != nil {
		fail("dodotest: bad fixture " + typ + ": " + err.Error())
	}
	data, _ := ev["data"].(map[string]any)
	if typ == "payment.failed" {
		data["subscription_ids"] = []string{subscriptionID}
	} else {
		data["subscription_id"] = subscriptionID
	}
	data["customer"] = map[string]any{keyCustomerID: customerID, keyEmail: "test@example.com", keyName: "Test"}
	data["metadata"] = metadata

	return mustMarshal(ev)
}

func EventRaw(typ string, data any) []byte {
	return mustMarshal(map[string]any{
		"business_id": "bus_test",
		"type":        typ,
		"timestamp":   "2027-01-15T00:00:00Z",
		"data":        data,
	})
}

func mustMarshal(v map[string]any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		fail("dodotest: " + err.Error())
	}

	return b
}

func fail(msg string) {
	panic(msg) //nolint:forbidigo // test helpers have no error to return and a bad fixture must stop the test
}
