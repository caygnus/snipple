package mcpgw

import (
	"encoding/json"
	"net/http"
)

type protectedResource struct {
	Resource             string   `json:"resource"`
	AuthorizationServers []string `json:"authorization_servers"`
	BearerMethods        []string `json:"bearer_methods_supported"`
	ResourceName         string   `json:"resource_name"`
}

func (g *Gateway) MetadataHandler() http.Handler {
	doc := protectedResource{
		Resource:             g.cfg.ResourceURL,
		AuthorizationServers: g.cfg.AuthorizationServers,
		BearerMethods:        []string{"header"},
		ResourceName:         g.cfg.ResourceName,
	}

	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		body, err := json.Marshal(doc)
		if err != nil {
			http.Error(w, "metadata unavailable", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(body)
	})
}
