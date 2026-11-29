package utils

import yaml "gopkg.in/yaml.v2"

// UnmarshalYAMLInterface is a wrapper for yaml.Unmarshal that
// knows how to unmarshal maps and lists.
func UnmarshalYAMLInterface(b []byte, i *interface{}) error {
	// Probe with a generic yaml.v2 decode first. If yaml reports a slice,
	// return it directly.
	var d interface{}
	if err := yaml.Unmarshal(b, &d); err != nil {
		return err
	}
	if _, ok := d.([]interface{}); ok {
		*i = d
		return nil
	}
	// Decode mappings into a MapSlice to preserve key order.
	var m yaml.MapSlice
	if err := yaml.Unmarshal(b, &m); err != nil {
		return err
	}
	*i = m
	return nil
}
