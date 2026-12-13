package schema

import (
	"bytes"
	"encoding/json"
	"errors"
)

// HTTP site updates are partial. Preserve omitted fields while allowing explicit
// empty strings and arrays to clear settings. Internal callers can still supply
// a complete SiteSettings without going through JSON.
func (input *UpdateSiteInput) UnmarshalJSON(data []byte) error {
	type plain UpdateSiteInput
	var decoded plain
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&decoded); err != nil {
		return err
	}
	var raw struct {
		Site map[string]json.RawMessage `json:"site"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.Site == nil {
		return errors.New("site must be an object")
	}
	*input = UpdateSiteInput(decoded)
	input.siteFields = raw.Site
	return nil
}
func (input UpdateSiteInput) mergeSite(current SiteSettings) (SiteSettings, error) {
	if input.siteFields == nil {
		return input.Site, nil
	}
	data, err := json.Marshal(current)
	if err != nil {
		return SiteSettings{}, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return SiteSettings{}, err
	}
	for key, value := range input.siteFields {
		// Sender and SEO forms allow explicit clears. Preserve nested fields that
		// API callers omit, rather than treating them as empty strings.
		if key == "email" || key == "seo" || key == "publication" || key == "brand" {
			var currentFields, patchFields map[string]json.RawMessage
			if len(fields[key]) > 0 {
				if err := json.Unmarshal(fields[key], &currentFields); err != nil {
					return SiteSettings{}, err
				}
			}
			if err := json.Unmarshal(value, &patchFields); err != nil {
				return SiteSettings{}, err
			}
			if currentFields == nil {
				currentFields = map[string]json.RawMessage{}
			}
			for field, patch := range patchFields {
				if bytes.Equal(bytes.TrimSpace(patch), []byte("null")) {
					delete(currentFields, field)
				} else {
					currentFields[field] = patch
				}
			}
			value, err = json.Marshal(currentFields)
			if err != nil {
				return SiteSettings{}, err
			}
		}
		fields[key] = value
	}
	data, err = json.Marshal(fields)
	if err != nil {
		return SiteSettings{}, err
	}
	var merged SiteSettings
	err = json.Unmarshal(data, &merged)
	return merged, err
}
