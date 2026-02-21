package main

import (
	"context"
	"net/url"

	"github.com/google/go-github/v69/github"
	"golang.org/x/oauth2"
)

// Repo holds the information we need from a GitHub repository.
type Repo struct {
	FullName string // "owner/repo"
	CloneURL string // HTTPS clone URL
}

// listRepos fetches all repositories the authenticated user has access to.
// baseURL can be overridden for testing; pass "" to use the default GitHub API.
func listRepos(baseURL, token string) ([]Repo, error) {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)

	client := github.NewClient(tc)
	if baseURL != "" {
		u, err := url.Parse(baseURL + "/")
		if err != nil {
			return nil, err
		}
		client.BaseURL = u
	}

	var allRepos []Repo
	opts := &github.RepositoryListOptions{
		Affiliation: "owner,collaborator,organization_member",
		ListOptions: github.ListOptions{PerPage: 100},
	}

	for {
		repos, resp, err := client.Repositories.List(ctx, "", opts)
		if err != nil {
			return nil, err
		}
		for _, r := range repos {
			allRepos = append(allRepos, Repo{
				FullName: r.GetFullName(),
				CloneURL: r.GetCloneURL(),
			})
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allRepos, nil
}
