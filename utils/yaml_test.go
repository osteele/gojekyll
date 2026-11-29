package utils

import (
	"testing"

	yaml "gopkg.in/yaml.v2"

	"github.com/stretchr/testify/require"
)

const mapYaml = "a: 1\nb: 2"
const listYaml = "- a\n- b"
const listOfMapsYaml = "- a: 1\n  b: 2\n- c: 3\n  d: 4"

func TestUnmarshalYAML(t *testing.T) {
	var d interface{}
	err := UnmarshalYAMLInterface([]byte(mapYaml), &d)
	require.NoError(t, err)
	switch d := d.(type) {
	case yaml.MapSlice:
		require.Len(t, d, 2)
		require.Equal(t, yaml.MapItem{Key: "a", Value: 1}, d[0])
	default:
		require.IsType(t, map[interface{}]interface{}{}, d)
	}

	err = UnmarshalYAMLInterface([]byte(listYaml), &d)
	require.NoError(t, err)
	require.IsType(t, d, []interface{}{})
	switch d := d.(type) {
	case []interface{}:
		require.Len(t, d, 2)
		require.Equal(t, "a", d[0])
	default:
		require.IsType(t, d, map[interface{}]interface{}{})
	}
}

func TestUnmarshalYAML_list_of_maps(t *testing.T) {
	var d interface{}
	err := UnmarshalYAMLInterface([]byte(listOfMapsYaml), &d)
	require.NoError(t, err)

	items, ok := d.([]interface{})
	require.True(t, ok, "expected []interface{}, got %T: %#v", d, d)
	require.Len(t, items, 2)

	first, ok := items[0].(map[interface{}]interface{})
	require.True(t, ok, "expected map[interface{}]interface{}, got %T", items[0])
	require.Equal(t, 1, first["a"])
	require.Equal(t, 2, first["b"])

	second, ok := items[1].(map[interface{}]interface{})
	require.True(t, ok, "expected map[interface{}]interface{}, got %T", items[1])
	require.Equal(t, 3, second["c"])
	require.Equal(t, 4, second["d"])
}
