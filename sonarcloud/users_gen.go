package sonarcloud

import (
	"encoding/json"
	"fmt"
	"github.com/emisgroup/go-sonarcloud/sonarcloud/paging"
	"github.com/emisgroup/go-sonarcloud/sonarcloud/users"
)

// AUTOMATICALLY GENERATED, DO NOT EDIT BY HAND!

type Users service

func (s *Users) Groups(r users.GroupsRequest, p paging.Params) (*users.GroupsResponse, error) {
	params := paramsFrom(r, p)

	req, err := s.client.GetRequest(fmt.Sprintf("%s/users/groups", API), params...)
	if err != nil {
		return nil, fmt.Errorf("could not create request: %+v", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error trying to execute request: %+v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		if errorResponse, err := ErrorResponseFrom(resp); err != nil {
			return nil, fmt.Errorf("received non 2xx status code (%d), but could not decode error response: %+v", resp.StatusCode, err)
		} else {
			return nil, errorResponse
		}
	}

	response := &users.GroupsResponse{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		return nil, fmt.Errorf("could not decode response: %+v", err)
	}
	return response, nil
}

func (s *Users) GroupsAll(r users.GroupsRequest) (*users.GroupsResponseAll, error) {
	p := paging.Params{
		P:  1,
		Ps: 100,
	}
	response := &users.GroupsResponseAll{}
	for {
		res, err := s.Groups(r, p)
		if err != nil {
			return nil, fmt.Errorf("error during call to users.Groups: %+v", err)
		}
		response.Groups = append(response.Groups, res.Groups...)
		if res.GetPaging().End() {
			break
		} else {
			p.P++
		}
	}
	return response, nil
}
