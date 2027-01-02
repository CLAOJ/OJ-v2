package polygon

// statement.go holds what an import says about the statement.

import "fmt"

// StatementLatex says that the statement was converted.
func StatementLatex() Message {
	return message("statement_latex",
		"The package has no PDF statement, so its LaTeX statement was turned into Markdown: read it before the problem is made public.", nil)
}

// StatementNone says that there is nothing to take as a statement.
func StatementNone() Message {
	return message("statement_none",
		"The package has neither a PDF nor a LaTeX statement: write one before the problem is made public.", nil)
}

// PicturesLeftOut names the pictures that stay a name in the text.
func PicturesLeftOut(names []string) Message {
	files := listed(names, shownName)
	return message("pictures_left_out",
		fmt.Sprintf("These pictures of the statement are missing or cannot be shown here: %s", files),
		map[string]string{"files": files})
}
