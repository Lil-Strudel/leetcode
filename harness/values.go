package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
)

var (
	listType = reflect.TypeFor[*ListNode]()
	treeType = reflect.TypeFor[*TreeNode]()
)

func decodeArgs(raw []string, types []reflect.Type) ([]reflect.Value, error) {
	if len(raw) != len(types) {
		return nil, fmt.Errorf("the case has %d arguments but the solution takes %d", len(raw), len(types))
	}
	values := make([]reflect.Value, len(raw))
	for i := range raw {
		values[i] = reflect.New(types[i]).Elem()
		if err := decode([]byte(raw[i]), values[i]); err != nil {
			return nil, fmt.Errorf("argument %d: %w", i+1, err)
		}
	}
	return values, nil
}

func decode(raw []byte, into reflect.Value) error {
	switch {
	case into.Type() == listType:
		head, err := buildList(raw)
		into.Set(reflect.ValueOf(head))
		return err
	case into.Type() == treeType:
		root, err := buildTree(raw)
		into.Set(reflect.ValueOf(root))
		return err
	case into.Kind() == reflect.Uint8:
		var char string
		if err := json.Unmarshal(raw, &char); err != nil {
			return err
		}
		if len(char) != 1 {
			return fmt.Errorf("%q is not a single byte", char)
		}
		into.SetUint(uint64(char[0]))
		return nil
	case into.Kind() == reflect.Slice:
		var items []json.RawMessage
		if err := json.Unmarshal(raw, &items); err != nil {
			return err
		}
		into.Set(reflect.MakeSlice(into.Type(), len(items), len(items)))
		for i, item := range items {
			if err := decode(item, into.Index(i)); err != nil {
				return err
			}
		}
		return nil
	default:
		return json.Unmarshal(raw, into.Addr().Interface())
	}
}

func encode(value reflect.Value) string {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(plain(value)); err != nil {
		panic(err)
	}
	return string(bytes.TrimSpace(out.Bytes()))
}

func plain(value reflect.Value) any {
	switch {
	case value.Type() == listType:
		return listValues(value.Interface().(*ListNode))
	case value.Type() == treeType:
		return treeValues(value.Interface().(*TreeNode))
	case value.Kind() == reflect.Uint8:
		return string(rune(value.Uint()))
	case value.Kind() == reflect.Slice:
		items := make([]any, value.Len())
		for i := range items {
			items[i] = plain(value.Index(i))
		}
		return items
	default:
		return value.Interface()
	}
}
