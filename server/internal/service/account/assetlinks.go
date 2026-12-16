package account

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/samber/lo"

	"github.com/omkar273/snipple/server/internal/config"
	ierr "github.com/omkar273/snipple/server/internal/errors"
)

type assetLink struct {
	Relation []string `json:"relation"`
	Target   struct {
		Namespace    string   `json:"namespace"`
		PackageName  string   `json:"package_name"`
		Fingerprints []string `json:"sha256_cert_fingerprints"`
	} `json:"target"`
}

func AssetLinks(cfg *config.Configuration) http.Handler {
	fingerprints := lo.FilterMap(strings.Split(cfg.Android.CertSHA256, ","), func(f string, _ int) (string, bool) {
		f = strings.ToUpper(strings.TrimSpace(f))

		return f, f != ""
	})

	link := assetLink{Relation: []string{"delegate_permission/common.handle_all_urls"}}
	link.Target.Namespace = "android_app"
	link.Target.PackageName = cfg.Android.PackageName
	link.Target.Fingerprints = fingerprints

	body, _ := json.Marshal([]assetLink{link}) //nolint:errchkjson // the body has plain fields

	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if len(fingerprints) == 0 {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(ierr.Respond(ierr.New(ierr.CodeNotFound, "not found"))) //nolint:errchkjson // the response has plain fields

			return
		}

		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(body)
	})
}
