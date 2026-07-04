package file

import (
	"encoding/json"
	"os"
)

const BASE_FILE = "db.json"

func CreateJsonDb(filepath string) error {
	content := DbJson{}
	b, err := json.MarshalIndent(content, "", " ")
	if err != nil {
		return err
	}
	err = os.WriteFile(filepath, b, 0644)
	return err
}

func ReadJsonDb(filepath string) ([]byte, error) {
	path, err := os.Stat(filepath)
	if err != nil {
		err_creating_file := CreateJsonDb(filepath)
		if err_creating_file != nil {
			return nil, DbJsonError{
				msg:      err.Error(),
				filepath: filepath,
			}
		}
		path, err = os.Stat(filepath)
		if err != nil {
			return nil, DbJsonError{
				msg:      err.Error(),
				filepath: filepath,
			}
		}
	}
	content, err := os.ReadFile(path.Name())
	if err != nil {
		return nil, DbJsonError{
			msg:      err.Error(),
			filepath: path.Name(),
		}
	}
	return content, nil
}

func ParseJsonBytes(c []byte) (*DbJson, error) {
	var content DbJson
	err := json.Unmarshal(c, &content)
	if err != nil {
		return nil, &DbJsonError{
			msg: err.Error(),
		}
	}
	return &content, nil
}

func SaveDb(path string, db *DbJson) error {
	b, err := json.Marshal(&db)
	if err != nil {
		return DbJsonError{
			msg: "Error trying to generate the new version database",
			filepath: path,
			err: err,
		}
	}
	err = os.WriteFile(path, b, 0644)
	if err != nil {
		return DbJsonError{
			msg: "Was not possible to save the database",
			filepath: path,
			err: err,
		}
	}
	return nil
}
