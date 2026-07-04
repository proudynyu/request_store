package file

import "fmt"

type DbJsonError struct {
	msg      string
	filepath string
	err		 error
}

func (d DbJsonError) Error() string {
	return fmt.Sprintf("Was not possible to open the file %v: %v", d.filepath, d.msg)
}
