package main

import (
	"archive/zip"
	"bytes"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
	"strings"

	"github.com/jlaffaye/ftp"
)

var ftpHost string
var ftpPathBase string

var file string
var outDir string

func init() {
	flag.StringVar(&ftpHost, "ftpHost", "wirelessftp.fcc.gov", "FTP host")
	flag.StringVar(&ftpPathBase, "ftpPathBase", "/pub/uls", "FTP path base")
	flag.StringVar(&file, "file", "", "File to fetch from FTP server")
	flag.StringVar(&outDir, "out", "", "Output directory")
}

func main() {
	flag.Parse()
	if ftpHost == "" || ftpPathBase == "" || file == "" {
		flag.Usage()
		return
	}

	if !strings.HasSuffix(file, ".zip") {
		slog.Error("file must have .zip extension:", "file", file)
		return
	}

	c, err := ftp.Dial(fmt.Sprintf("%s:21", ftpHost))
	if err != nil {
		slog.Error("failed to connect to FTP server:", "host", ftpHost, "err", err)
		return
	}

	err = c.Login("anonymous", "anonymous")
	if err != nil {
		slog.Error("failed to login to FTP server:", "host", ftpHost, "err", err)
		return
	}

	r, err := c.Retr(path.Join(ftpPathBase, file))
	if err != nil {
		slog.Error("failed to retrieve file from FTP server:", "host", ftpHost, "path", path.Join(ftpPathBase, file), "err", err)
		return
	}
	defer r.Close()

	buf, err := io.ReadAll(r)
	if err != nil {
		slog.Error("failed to read file from FTP server:", "host", ftpHost, "path", path.Join(ftpPathBase, file), "err", err)
		return
	}
	if outDir == "" {
		outDir = strings.TrimSuffix(path.Base(file), ".zip")
	}

	err = c.Quit()
	if err != nil {
		slog.Error("failed to quit FTP session:", "host", ftpHost, "err", err)
		return
	}

	zipReader, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	if err != nil {
		slog.Error("failed to create zip reader:", "err", err)
		return
	}

	err = os.MkdirAll(outDir, 0755)
	if err != nil {
		slog.Error("failed to create output directory:", "path", outDir, "err", err)
		return
	}

	for _, f := range zipReader.File {
		slog.Info("found file", "name", f.Name)
		dest := path.Join(outDir, f.Name)
		rc, err := f.Open()
		if err != nil {
			slog.Error("failed to open file in zip:", "name", f.Name, "err", err)
			return
		}
		defer rc.Close()

		outFile, err := os.Create(dest)
		if err != nil {
			slog.Error("failed to create output file:", "path", dest, "err", err)
			return
		}
		defer outFile.Close()

		_, err = io.Copy(outFile, rc)
		if err != nil {
			slog.Error("failed to write output file:", "path", dest, "err", err)
			return
		}
	}

}
