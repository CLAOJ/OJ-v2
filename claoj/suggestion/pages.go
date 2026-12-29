package suggestion

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// PagesRe is a choice of pages, such as 2-3 or 1,4-5.
var PagesRe = regexp.MustCompile(`^\d{1,4}(-\d{1,4})?(,\d{1,4}(-\d{1,4})?){0,19}$`)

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
	model.ConfigPath = "disable" // no settings folder in the home directory
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed
	var cut bytes.Buffer
	if err := api.Trim(f, &cut, strings.Split(pages, ","), conf); err != nil {
		return nil, err
	}
	return bytes.NewReader(cut.Bytes()), nil
}
