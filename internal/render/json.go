package render

import "encoding/json"

func JSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
