package domain

import "errors"

type Donor struct {
	ID       string
	Name     string
	Location string
}

func NewDonor(id, name, location string) (*Donor, error) {
	if id == "" {
		return nil, errors.New("id cannot be empty")
	}
	if name == "" {
		return nil, errors.New("name cannot be empty")
	}
	if location == "" {
		return nil, errors.New("location cannot be empty")
	}

	return &Donor{
		ID:       id,
		Name:     name,
		Location: location,
	}, nil
}
