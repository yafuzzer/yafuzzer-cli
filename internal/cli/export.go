package cli

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

type exportOptions struct {
	command                         *cobra.Command
	projectName, output             string
	report, corpus, logs, artifacts bool
}

func (f *exportOptions) bindExport(c *cobra.Command) {
	f.command = c
	c.Flags().StringVarP(&f.output, "output", "o", "", "Export destination (- for stdout)")
	c.Flags().BoolVar(&f.report, "report", false, "Export report")
	c.Flags().BoolVar(&f.logs, "logs", false, "Export full logs")
	c.Flags().BoolVar(&f.corpus, "corpus", false, "Export retained corpus")
	c.Flags().BoolVar(&f.artifacts, "artifacts", false, "Export run artifacts")
}
func exportable(r record) bool {
	status := sessionStatus(r)
	return (status == "completed" || status == "finished") && field(r, "ended_at") != "" && field(r, "reason") != "requested"
}
func (f flags) download(s session, r record, short string) error {
	if !exportable(r) {
		return errorsx.New(6, "export requires a completed run")
	}
	selected := map[string]bool{"report": f.report, "corpus": f.corpus, "logs": f.logs, "artifacts": f.artifacts}
	q := url.Values{}
	for k, v := range selected {
		if v {
			q.Add("include", k)
		}
	}
	all := len(q) == 0
	standalone := f.report && len(q["include"]) == 1
	ext := ".txt"
	if s.JSON {
		ext = ".json"
	}
	name := f.output
	if name == "" {
		if !project.ValidName(short) || !project.ValidName(field(r, "target")) || !project.ValidName(f.projectName) {
			return invalid()
		}
		name = f.projectName + "-" + field(r, "target") + "-" + short
		if standalone {
			name += ext
		} else {
			name += ".tar.gz"
		}
	}
	endpoint := client.Path("runs", field(r, "id"), "export")
	if !all {
		endpoint += "?" + q.Encode()
	}
	write := func(w io.Writer) error {
		var archive *tar.Writer
		var gz *gzip.Writer
		if !standalone {
			gz = gzip.NewWriter(w)
			archive = tar.NewWriter(gz)
		}
		files := map[string]string{}
		manifest := record{"run_id": r["id"], "target": r["target"], "project": f.projectName, "project_id": r["project"], "revision": r["revision"], "environment_revision": r["environment_revision"], "state_id": r["state_id"], "engine_version": nil, "sha256": files}
		put := func(key string, n int64, reader io.Reader) error {
			if standalone {
				_, err := io.CopyN(w, reader, n)
				return err
			}
			if err := archive.WriteHeader(&tar.Header{Name: key, Size: n, Mode: 0600}); err != nil {
				return err
			}
			h := sha256.New()
			if _, err := io.CopyN(io.MultiWriter(archive, h), reader, n); err != nil {
				return err
			}
			files[key] = fmt.Sprintf("%x", h.Sum(nil))
			return nil
		}
		seen := map[string]bool{}
		receive := func(src io.Reader) error {
			tr := tar.NewReader(src)
			for {
				hdr, err := tr.Next()
				if err == io.EOF {
					break
				}
				if err != nil {
					return err
				}
				key := hdr.Name
				if hdr.Typeflag != tar.TypeReg || seen[key] || !safeExportPath(key) {
					return fmt.Errorf("unsafe export entry")
				}
				seen[key] = true
				switch key {
				case "report.json", "config.json":
					if hdr.Size > 8<<20 {
						return fmt.Errorf("oversized metadata")
					}
					decoder := json.NewDecoder(tr)
					decoder.UseNumber()
					var b bytes.Buffer
					if key == "report.json" {
						var v record
						if !all && !f.report || decoder.Decode(&v) != nil {
							return fmt.Errorf("invalid report")
						}
						status := field(v, "status")
						manifest["report_status"] = status
						if status != "complete" {
							if !all || (status != "absent" && status != "malformed" && status != "unavailable") || v["report"] != nil || decoder.Decode(new(any)) != io.EOF {
								return fmt.Errorf("invalid report")
							}
							fmt.Fprintf(f.command.ErrOrStderr(), "yaf: warning: report %s, exporting retained files only\n", status)
							continue
						}
						rep, ok := v["report"].(record)
						if !ok {
							return fmt.Errorf("missing report")
						}
						manifest["engine"] = rep["engine"]
						manifest["synthetic"] = rep["synthetic"]
						manifest["engine_version"] = rep["engine_version"]
						if err = renderReport(&b, s.JSON, v, r, f.projectName); err != nil {
							return err
						}
						key = "report" + ext
					} else {
						var cfg project.Config
						if !all || decoder.Decode(&cfg) != nil || cfg.Project.Name != f.projectName {
							return fmt.Errorf("invalid revision")
						}
						if err = toml.NewEncoder(&b).Encode(cfg); err != nil {
							return err
						}
						key = "yafuzzer.toml"
					}
					if decoder.Decode(new(any)) != io.EOF {
						return fmt.Errorf("trailing metadata")
					}
					if err = put(key, int64(b.Len()), &b); err != nil {
						return err
					}
				default:
					part, _, found := strings.Cut(key, "/")
					allowed, known := selected[part]
					if !found || !known || part == "report" || (!all && !allowed) {
						return fmt.Errorf("unexpected export entry")
					}
					if err = put(key, hdr.Size, tr); err != nil {
						return err
					}
				}
			}
			return nil
		}
		if err := s.Read(s.Context, endpoint, receive); err != nil {
			return err
		}
		if (all || f.report) && !seen["report.json"] {
			return fmt.Errorf("missing report")
		}
		if standalone {
			return nil
		}
		if rev, _ := number(r["revision"]); all && rev > 0 && !seen["config.json"] {
			return fmt.Errorf("missing revision")
		}
		if len(files) == 0 {
			return errorsx.New(4, "no files in selection")
		}
		data, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return err
		}
		if err = put("manifest.json", int64(len(data)), bytes.NewReader(data)); err != nil {
			return err
		}
		if err = archive.Close(); err != nil {
			return err
		}
		return gz.Close()
	}
	if name == "-" {
		if standalone {
			var b bytes.Buffer
			if err := write(&b); err != nil {
				return err
			}
			_, err := b.WriteTo(s.Writer)
			return err
		}
		return write(s.Writer)
	}
	replace := false
	if st, err := os.Lstat(name); err == nil {
		if !st.Mode().IsRegular() {
			return fmt.Errorf("destination is not a regular file")
		}
		if !f.yes {
			if err = confirm(f.command, fmt.Sprintf("Replace %q?", name), ""); err != nil {
				return err
			}
		}
		replace = true
	} else if !os.IsNotExist(err) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(name), ".yaf-export-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = write(tmp)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if replace {
		err = os.Rename(tmp.Name(), name)
	} else {
		err = os.Link(tmp.Name(), name)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(s.Writer, name)
	return err
}
func safeExportPath(key string) bool {
	return key != "" && key != "." && key != ".." && !strings.HasPrefix(key, "../") && !path.IsAbs(key) && path.Clean(key) == key && !strings.Contains(key, "\\") && strings.IndexFunc(key, unicode.IsControl) < 0
}
