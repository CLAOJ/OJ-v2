package suggestion

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// PagesRe is a choice of pages, such as 2-3 or 1,4-5.
var PagesRe = regexp.MustCompile(`^\d{1,4}(-\d{1,4})?(,\d{1,4}(-\d{1,4})?){0,19}$`)

// PageCount is the number of pages of a stored PDF. The library may panic on a
// broken file, which is an error here.
func PageCount(fileID string) (n int, err error) {
	defer func() {
		if p := recover(); p != nil {
			n, err = 0, fmt.Errorf("the PDF cannot be read: %v", p)
		}
	}()
	f, err := os.Open(Path(fileID))
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return api.PageCount(f, pdfConfig())
}

// PagesWithin reports whether every chosen page is one of count pages, and every
// range goes upwards.
func PagesWithin(pages string, count int) bool {
	for _, part := range strings.Split(pages, ",") {
		from, to, isRange := strings.Cut(part, "-")
		first, err := strconv.Atoi(from)
		last := first
		if err == nil && isRange {
			last, err = strconv.Atoi(to)
		}
		if err != nil || first < 1 || last < first || last > count {
			return false
		}
	}
	return true
}

func pdfConfig() *model.Configuration {
	model.ConfigPath = "disable" // no settings folder in the home directory
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed
	return conf
}

// CutPages returns the chosen pages of a stored PDF. The library may panic on a
// broken file, which is an error here.
func CutPages(fileID, pages string) (out io.ReadSeeker, err error) {
	defer func() {
		if p := recover(); p != nil {
			out, err = nil, fmt.Errorf("the PDF cannot be cut: %v", p)
		}
	}()
	pages = strings.ReplaceAll(pages, " ", "")
	if !PagesRe.MatchString(pages) {
		return nil, errors.New("the pages must look like 2-3 or 1,4-5")
	}
	f, err := os.Open(Path(fileID))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cut bytes.Buffer
	if err := api.Trim(f, &cut, strings.Split(pages, ","), pdfConfig()); err != nil {
		return nil, err
	}
	return bytes.NewReader(cut.Bytes()), nil
}
