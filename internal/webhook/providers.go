package webhook

import (
	"encoding/json"
	"strings"
)

type githubCommit struct {
	ID       string   `json:"id"`
	Added    []string `json:"added"`
	Removed  []string `json:"removed"`
	Modified []string `json:"modified"`
}

type githubPayload struct {
	Ref        string         `json:"ref"`
	After      string         `json:"after"`
	HeadCommit *githubCommit  `json:"head_commit"`
	Commits    []githubCommit `json:"commits"`
	Sender     struct {
		Login string `json:"login"`
	} `json:"sender"`
	Pusher struct {
		Name string `json:"name"`
	} `json:"pusher"`
	Repository struct {
		CloneURL string `json:"clone_url"`
		HTMLURL  string `json:"html_url"`
	} `json:"repository"`
	Action      string `json:"action"`
	Number      int    `json:"number"`
	PullRequest *struct {
		Head struct {
			Ref string `json:"ref"`
			SHA string `json:"sha"`
		} `json:"head"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
		User struct {
			Login string `json:"login"`
		} `json:"user"`
	} `json:"pull_request"`
	Issue *struct {
		Number      int `json:"number"`
		PullRequest *struct {
			URL string `json:"url"`
		} `json:"pull_request"`
	} `json:"issue"`
	Comment *struct {
		ID   json.Number `json:"id"`
		Body string      `json:"body"`
		User struct {
			Login string `json:"login"`
		} `json:"user"`
	} `json:"comment"`
	Release *struct {
		TagName string `json:"tag_name"`
	} `json:"release"`
}

// parseGitHub maps a GitHub event and payload to a delivery. handled is false
// for an event or action this receiver does not start runs for.
func parseGitHub(event string, body []byte) (delivery Delivery, handled bool) {
	var payload githubPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return Delivery{}, false
	}
	delivery.Repository = payload.Repository.CloneURL
	if delivery.Repository == "" {
		delivery.Repository = payload.Repository.HTMLURL
	}
	delivery.Actor = payload.Sender.Login
	if delivery.Actor == "" {
		delivery.Actor = payload.Pusher.Name
	}

	switch event {
	case "ping":
		delivery.Event = eventPing
		return delivery, true
	case "push":
		delivery.Event = eventPush
		delivery.Branch, delivery.ReleaseTag = branchFromRef(payload.Ref)
		if payload.HeadCommit != nil {
			delivery.Commit = payload.HeadCommit.ID
		} else {
			delivery.Commit = payload.After
		}
		for _, commit := range payload.Commits {
			delivery.Files = append(delivery.Files, commit.Added...)
			delivery.Files = append(delivery.Files, commit.Removed...)
			delivery.Files = append(delivery.Files, commit.Modified...)
		}
		return delivery, true
	case "pull_request":
		switch payload.Action {
		case "opened", "synchronize", "reopened":
		default:
			return Delivery{}, false
		}
		if payload.PullRequest == nil {
			return Delivery{}, false
		}
		delivery.Event = eventPullRequest
		delivery.PullRequestNumber = payload.Number
		delivery.Branch = payload.PullRequest.Head.Ref
		delivery.BaseBranch = payload.PullRequest.Base.Ref
		delivery.Commit = payload.PullRequest.Head.SHA
		if payload.PullRequest.User.Login != "" {
			delivery.Actor = payload.PullRequest.User.Login
		}
		// GitHub only reports the changed-file count in the payload; the file
		// list needs an API call, so a pull request matches on its branch.
		return delivery, true
	case "issue_comment":
		// Only a new comment on a pull request can command a run. The issue
		// payload carries the PR number but not its branch or head commit;
		// the receiver resolves those from the API.
		if payload.Action != "created" || payload.Issue == nil ||
			payload.Issue.PullRequest == nil || payload.Comment == nil {
			return Delivery{}, false
		}
		command := terrakubeCommand(payload.Comment.Body)
		if command == "" {
			return Delivery{}, false
		}
		delivery.Event = eventPullRequest
		delivery.IsComment = true
		delivery.CommentCommand = command
		delivery.CommentID = payload.Comment.ID.String()
		delivery.CommentBody = strings.TrimSpace(payload.Comment.Body)
		delivery.PullRequestNumber = payload.Issue.Number
		if payload.Comment.User.Login != "" {
			delivery.Actor = payload.Comment.User.Login
		}
		return delivery, true
	case "release":
		if payload.Action != "created" || payload.Release == nil {
			return Delivery{}, false
		}
		delivery.Event = eventRelease
		delivery.ReleaseTag = payload.Release.TagName
		delivery.Branch = payload.Release.TagName
		return delivery, true
	default:
		return Delivery{}, false
	}
}

type gitlabCommit struct {
	ID       string   `json:"id"`
	Added    []string `json:"added"`
	Removed  []string `json:"removed"`
	Modified []string `json:"modified"`
}

type gitlabPayload struct {
	ObjectKind   string         `json:"object_kind"`
	Ref          string         `json:"ref"`
	CheckoutSHA  string         `json:"checkout_sha"`
	UserUsername string         `json:"user_username"`
	UserName     string         `json:"user_name"`
	Commits      []gitlabCommit `json:"commits"`
	Project      struct {
		GitHTTPURL        string `json:"git_http_url"`
		WebURL            string `json:"web_url"`
		PathWithNamespace string `json:"path_with_namespace"`
	} `json:"project"`
	Action           string `json:"action"`
	Tag              string `json:"tag"`
	ObjectAttributes *struct {
		Action       string      `json:"action"`
		SourceBranch string      `json:"source_branch"`
		TargetBranch string      `json:"target_branch"`
		Note         string      `json:"note"`
		NoteableType string      `json:"noteable_type"`
		ID           json.Number `json:"id"`
		LastCommit   *struct {
			ID string `json:"id"`
		} `json:"last_commit"`
	} `json:"object_attributes"`
	MergeRequest *struct {
		IID          int    `json:"iid"`
		SourceBranch string `json:"source_branch"`
		TargetBranch string `json:"target_branch"`
		LastCommit   *struct {
			ID string `json:"id"`
		} `json:"last_commit"`
	} `json:"merge_request"`
	User *struct {
		Username string      `json:"username"`
		ID       json.Number `json:"id"`
	} `json:"user"`
}

// parseGitLab maps a GitLab event and payload to a delivery. GitLab names the
// event in the body instead of a header.
func parseGitLab(body []byte) (delivery Delivery, handled bool) {
	var payload gitlabPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return Delivery{}, false
	}
	delivery.Repository = payload.Project.GitHTTPURL
	if delivery.Repository == "" {
		delivery.Repository = payload.Project.WebURL
	}
	delivery.Actor = payload.UserUsername
	if delivery.Actor == "" {
		delivery.Actor = payload.UserName
	}

	switch payload.ObjectKind {
	case "push", "tag_push":
		delivery.Event = eventPush
		delivery.Branch, delivery.ReleaseTag = branchFromRef(payload.Ref)
		delivery.Commit = payload.CheckoutSHA
		for _, commit := range payload.Commits {
			delivery.Files = append(delivery.Files, commit.Added...)
			delivery.Files = append(delivery.Files, commit.Removed...)
			delivery.Files = append(delivery.Files, commit.Modified...)
		}
		return delivery, true
	case "merge_request":
		if payload.ObjectAttributes == nil {
			return Delivery{}, false
		}
		switch payload.ObjectAttributes.Action {
		case "open", "update", "reopen":
		default:
			return Delivery{}, false
		}
		delivery.Event = eventPullRequest
		delivery.Branch = payload.ObjectAttributes.SourceBranch
		delivery.BaseBranch = payload.ObjectAttributes.TargetBranch
		if payload.ObjectAttributes.LastCommit != nil {
			delivery.Commit = payload.ObjectAttributes.LastCommit.ID
		}
		// GitLab reports merge request changes only through its API.
		return delivery, true
	case "note":
		// A note event is a comment on a merge request; other noteable types
		// are ignored. The payload already carries the MR's branch and commit.
		if payload.ObjectAttributes == nil || payload.ObjectAttributes.NoteableType != "MergeRequest" ||
			payload.MergeRequest == nil || payload.MergeRequest.IID == 0 {
			return Delivery{}, false
		}
		command := terrakubeCommand(payload.ObjectAttributes.Note)
		if command == "" {
			return Delivery{}, false
		}
		delivery.Event = eventPullRequest
		delivery.IsComment = true
		delivery.CommentCommand = command
		delivery.CommentID = payload.ObjectAttributes.ID.String()
		delivery.CommentBody = strings.TrimSpace(payload.ObjectAttributes.Note)
		delivery.PullRequestNumber = payload.MergeRequest.IID
		delivery.Branch = payload.MergeRequest.SourceBranch
		delivery.BaseBranch = payload.MergeRequest.TargetBranch
		if payload.MergeRequest.LastCommit != nil {
			delivery.Commit = payload.MergeRequest.LastCommit.ID
		}
		if payload.User != nil && payload.User.Username != "" {
			delivery.Actor = payload.User.Username
		}
		if payload.User != nil {
			delivery.CommentAuthorID = payload.User.ID.String()
		}
		return delivery, true
	case "release":
		if payload.Action != "" && payload.Action != "create" {
			return Delivery{}, false
		}
		delivery.Event = eventRelease
		delivery.ReleaseTag = payload.Tag
		delivery.Branch = payload.Tag
		return delivery, true
	case "ping":
		delivery.Event = eventPing
		return delivery, true
	default:
		return Delivery{}, false
	}
}

func trimDedupe(files []string) []string {
	seen := make(map[string]bool, len(files))
	kept := files[:0]
	for _, file := range files {
		file = strings.TrimSpace(file)
		if file == "" || seen[file] {
			continue
		}
		seen[file] = true
		kept = append(kept, file)
	}
	return kept
}

// bitbucketPayload is the subset of a Bitbucket Cloud hook payload the
// receiver reads.
type bitbucketPayload struct {
	Push *struct {
		Changes []struct {
			New struct {
				Name   string `json:"name"`
				Type   string `json:"type"`
				Target struct {
					Hash   string `json:"hash"`
					Author struct {
						Raw string `json:"raw"`
					} `json:"author"`
				} `json:"target"`
			} `json:"new"`
			Links struct {
				Diff struct {
					Href string `json:"href"`
				} `json:"diff"`
			} `json:"links"`
		} `json:"changes"`
	} `json:"push"`
	PullRequest *bitbucketPullRequest `json:"pullrequest"`
	Comment     *struct {
		ID      json.Number `json:"id"`
		Content struct {
			Raw string `json:"raw"`
		} `json:"content"`
		User struct {
			DisplayName string `json:"display_name"`
			UUID        string `json:"uuid"`
		} `json:"user"`
	} `json:"comment"`
	Repository struct {
		FullName string `json:"full_name"`
		Links    struct {
			HTML struct {
				Href string `json:"href"`
			} `json:"html"`
			Self struct {
				Href string `json:"href"`
			} `json:"self"`
		} `json:"links"`
	} `json:"repository"`
	Actor struct {
		DisplayName string `json:"display_name"`
	} `json:"actor"`
}

type bitbucketPullRequest struct {
	ID          int          `json:"id"`
	Source      bitbucketRef `json:"source"`
	Destination bitbucketRef `json:"destination"`
	Links       struct {
		Diff struct {
			Href string `json:"href"`
		} `json:"diff"`
	} `json:"links"`
}

type bitbucketRef struct {
	Branch struct {
		Name string `json:"name"`
	} `json:"branch"`
	Commit struct {
		Hash string `json:"hash"`
	} `json:"commit"`
}

// parseBitbucket maps a Bitbucket Cloud hook event and payload to one delivery.
// The v1 receiver starts a single run per delivery, so a multi-change push
// prefers its first branch change, as upstream does; v2 uses
// parseBitbucketDeliveries to fan out one delivery per change.
func parseBitbucket(event string, body []byte) (delivery Delivery, handled bool) {
	deliveries, handled := parseBitbucketDeliveries(event, body)
	if !handled || len(deliveries) == 0 {
		return Delivery{}, handled
	}
	for _, candidate := range deliveries {
		if candidate.Event == eventPush {
			return candidate, true
		}
	}
	return deliveries[0], true
}

// parseBitbucketDeliveries maps a Bitbucket Cloud hook event and payload to one
// delivery per changed ref. The event key is the X-Event-Key header.
func parseBitbucketDeliveries(event string, body []byte) ([]Delivery, bool) {
	var payload bitbucketPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, false
	}
	base := Delivery{
		Repository: payload.Repository.Links.HTML.Href,
		Actor:      payload.Actor.DisplayName,
	}

	switch event {
	case "repo:push":
		if payload.Push == nil || len(payload.Push.Changes) == 0 {
			return nil, false
		}
		deliveries := make([]Delivery, 0, len(payload.Push.Changes))
		for _, change := range payload.Push.Changes {
			delivery := base
			switch change.New.Type {
			case "tag":
				delivery.Event = eventRelease
				delivery.ReleaseTag = change.New.Name
				delivery.Branch = change.New.Name
			case "branch":
				delivery.Event = eventPush
				delivery.Branch = change.New.Name
			default:
				// A delete-only change carries no new ref to run.
				continue
			}
			delivery.Commit = change.New.Target.Hash
			if email := authorEmail(change.New.Target.Author.Raw); email != "" {
				delivery.Actor = email
			}
			delivery.DiffURL = change.Links.Diff.Href
			if delivery.Event == eventPush && delivery.DiffURL == "" && delivery.Commit != "" {
				// Bitbucket omits links.diff on a new-branch push; the repository
				// diff endpoint still yields the changed files.
				if self := strings.TrimRight(payload.Repository.Links.Self.Href, "/"); self != "" {
					delivery.DiffURL = self + "/diff/" + delivery.Commit
				}
			}
			deliveries = append(deliveries, delivery)
		}
		if len(deliveries) == 0 {
			return nil, false
		}
		return deliveries, true
	case "pullrequest:created", "pullrequest:updated":
		if payload.PullRequest == nil {
			return nil, false
		}
		delivery := base
		delivery.Event = eventPullRequest
		delivery.PullRequestNumber = payload.PullRequest.ID
		delivery.Branch = payload.PullRequest.Source.Branch.Name
		delivery.BaseBranch = payload.PullRequest.Destination.Branch.Name
		delivery.Commit = payload.PullRequest.Source.Commit.Hash
		delivery.DiffURL = payload.PullRequest.Links.Diff.Href
		return []Delivery{delivery}, true
	case "pullrequest:comment_created":
		if payload.PullRequest == nil || payload.Comment == nil {
			return nil, false
		}
		body := strings.TrimSpace(payload.Comment.Content.Raw)
		command := terrakubeCommand(body)
		if command == "" {
			return nil, false
		}
		delivery := base
		delivery.Event = eventPullRequest
		delivery.IsComment = true
		delivery.CommentCommand = command
		delivery.CommentID = payload.Comment.ID.String()
		delivery.CommentBody = body
		delivery.PullRequestNumber = payload.PullRequest.ID
		delivery.Branch = payload.PullRequest.Source.Branch.Name
		delivery.BaseBranch = payload.PullRequest.Destination.Branch.Name
		delivery.Commit = payload.PullRequest.Source.Commit.Hash
		delivery.DiffURL = payload.PullRequest.Links.Diff.Href
		if payload.Comment.User.DisplayName != "" {
			delivery.Actor = payload.Comment.User.DisplayName
		}
		delivery.CommentAuthorID = payload.Comment.User.UUID
		return []Delivery{delivery}, true
	default:
		return nil, false
	}
}

// authorEmail extracts the address from Bitbucket's "Name <email>" author.
func authorEmail(raw string) string {
	open := strings.Index(raw, "<")
	close := strings.Index(raw, ">")
	if open < 0 || close <= open {
		return ""
	}
	return strings.TrimSpace(raw[open+1 : close])
}

// azurePayload is the subset of an Azure DevOps service hook payload the
// receiver reads. Every event wraps its own document in resource.
type azurePayload struct {
	EventType string `json:"eventType"`
	Resource  struct {
		RefUpdates []struct {
			Name        string `json:"name"`
			OldObjectID string `json:"oldObjectId"`
			NewObjectID string `json:"newObjectId"`
		} `json:"refUpdates"`
		Repository azureRepository `json:"repository"`
		PushedBy   azureUser       `json:"pushedBy"`
		CreatedBy  azureUser       `json:"createdBy"`
		Commits    []struct {
			CommitID string `json:"commitId"`
			Changes  []struct {
				Item struct {
					Path string `json:"path"`
				} `json:"item"`
			} `json:"changes"`
		} `json:"commits"`
		PullRequestID         int    `json:"pullRequestId"`
		SourceRefName         string `json:"sourceRefName"`
		TargetRefName         string `json:"targetRefName"`
		LastMergeSourceCommit struct {
			CommitID string `json:"commitId"`
		} `json:"lastMergeSourceCommit"`
		Comment struct {
			Content string    `json:"content"`
			Author  azureUser `json:"author"`
		} `json:"comment"`
		PullRequest struct {
			PullRequestID         int    `json:"pullRequestId"`
			SourceRefName         string `json:"sourceRefName"`
			TargetRefName         string `json:"targetRefName"`
			LastMergeSourceCommit struct {
				CommitID string `json:"commitId"`
			} `json:"lastMergeSourceCommit"`
			Repository azureRepository `json:"repository"`
		} `json:"pullRequest"`
	} `json:"resource"`
}

type azureRepository struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	WebURL    string `json:"webUrl"`
	RemoteURL string `json:"remoteUrl"`
}

type azureUser struct {
	DisplayName string `json:"displayName"`
	UniqueName  string `json:"uniqueName"`
}

func (u azureUser) name() string {
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.UniqueName
}

// parseAzure maps an Azure DevOps service hook payload to a delivery. Changed
// files are read from the payload's commit list when it carries one; the API
// is not called, so a path filter falls back to the branch when it is absent.
func parseAzure(body []byte) (delivery Delivery, handled bool) {
	var payload azurePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return Delivery{}, false
	}
	resource := payload.Resource
	delivery.Repository = resource.Repository.WebURL
	if delivery.Repository == "" {
		delivery.Repository = resource.Repository.RemoteURL
	}

	switch payload.EventType {
	case "git.push":
		if len(resource.RefUpdates) == 0 {
			return Delivery{}, false
		}
		ref := resource.RefUpdates[0]
		simplified := strings.TrimPrefix(strings.TrimPrefix(ref.Name, "refs/heads/"), "refs/tags/")
		if strings.HasPrefix(ref.Name, "refs/tags/") {
			delivery.Event = eventRelease
			delivery.ReleaseTag = simplified
			delivery.Branch = simplified
		} else {
			delivery.Event = eventPush
			delivery.Branch = simplified
		}
		delivery.Commit = ref.NewObjectID
		if delivery.Commit == "" && len(resource.Commits) > 0 {
			delivery.Commit = resource.Commits[len(resource.Commits)-1].CommitID
		}
		delivery.Actor = resource.PushedBy.name()
		for _, commit := range resource.Commits {
			for _, change := range commit.Changes {
				delivery.Files = append(delivery.Files, strings.TrimPrefix(change.Item.Path, "/"))
			}
		}
		return delivery, true
	case "git.pullrequest.created", "git.pullrequest.updated":
		if resource.PullRequestID == 0 {
			return Delivery{}, false
		}
		delivery.Event = eventPullRequest
		delivery.PullRequestNumber = resource.PullRequestID
		delivery.Branch = azureBranch(resource.SourceRefName)
		// shortcut: Azure DevOps omits targetRefName on some deliveries and
		// upstream falls back to its REST API; that read is not made here.
		delivery.BaseBranch = azureBranch(resource.TargetRefName)
		delivery.Commit = resource.LastMergeSourceCommit.CommitID
		delivery.Actor = resource.CreatedBy.name()
		return delivery, true
	case "ms.vss-code.git-pullrequest-comment-event":
		comment := strings.TrimSpace(resource.Comment.Content)
		command := terrakubeCommand(comment)
		if command == "" || resource.PullRequest.PullRequestID == 0 {
			return Delivery{}, false
		}
		delivery.Event = eventPullRequest
		delivery.IsComment = true
		delivery.CommentCommand = command
		delivery.CommentBody = comment
		delivery.PullRequestNumber = resource.PullRequest.PullRequestID
		delivery.Branch = azureBranch(resource.PullRequest.SourceRefName)
		delivery.BaseBranch = azureBranch(resource.PullRequest.TargetRefName)
		delivery.Commit = resource.PullRequest.LastMergeSourceCommit.CommitID
		delivery.Actor = resource.Comment.Author.name()
		if delivery.Repository == "" {
			delivery.Repository = resource.PullRequest.Repository.WebURL
			if delivery.Repository == "" {
				delivery.Repository = resource.PullRequest.Repository.RemoteURL
			}
		}
		return delivery, true
	default:
		return Delivery{}, false
	}
}

// azureBranch strips the full ref prefix Azure sends.
func azureBranch(ref string) string {
	ref = strings.TrimPrefix(ref, "refs/heads/")
	return strings.TrimPrefix(ref, "refs/tags/")
}
