// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import "gopkg.in/yaml.v3"

// RefList is a field that takes one reference or a list of them: it decodes
// a scalar as a list of one and encodes a list of one as the scalar.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RefList []string

// UnmarshalYAML decodes a scalar or a sequence of scalars.
// TRLC-LINKS: REQ-EMG-310
func (r *RefList) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		*r = RefList{node.Value}
		return nil
	}
	var list []string
	if err := node.Decode(&list); err != nil {
		return err
	}
	*r = list
	return nil
}

// MarshalYAML encodes a list of one as its scalar.
// TRLC-LINKS: REQ-EMG-310
func (r RefList) MarshalYAML() (any, error) {
	if len(r) == 1 {
		return r[0], nil
	}
	return []string(r), nil
}
