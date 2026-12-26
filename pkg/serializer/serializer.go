package serializer

import "encoding/json"

// Serialzer serializes a value to a byte array
// @param v any value to serialize
// @return []byte the serialized value
// @return error if the serialization fails
func Serialzer(v any) ([]byte, error){
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Deserialzer deserializes a byte array to a value
// @param data []byte the byte array to deserialize
// @param v any the value to deserialize to
// @return error if the deserialization fails
func Deserialzer(data []byte, v any) error{
	return json.Unmarshal(data, v)
}