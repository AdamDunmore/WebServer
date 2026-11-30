package routes

import (
	"io"
	"net/http"
	"os/exec"
	// "strings"
)

func RegisterImportDownload(mux *http.ServeMux, sessions map[string]*bool, music_dir string) {
	mux.Handle("/api/import_download", RegisterAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data string;

		b, err := io.ReadAll(r.Body);
		if err != nil {
			http.Error(w, "Invalid Request", http.StatusBadRequest)
			return
		}
		data = string(b);

		cmd := exec.Command(
			"mv",
			music_dir + "/Downloads/" + data,
			music_dir + "/Downloads/Import/" + data,
		) 
		
		output, err := cmd.CombinedOutput()
		if err != nil {
			http.Error(w, "Getting downloads failed: "+string(output), http.StatusInternalServerError,)
			return
		}

		w.Write([]byte("Import successful"))
	}), sessions))

}
