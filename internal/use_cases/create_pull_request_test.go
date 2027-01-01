package use_cases_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/InditexTech/gh-sherpa/internal/config"
	"github.com/InditexTech/gh-sherpa/internal/domain"
	"github.com/InditexTech/gh-sherpa/internal/domain/issue_types"
	domainFakes "github.com/InditexTech/gh-sherpa/internal/fakes/domain"
	"github.com/InditexTech/gh-sherpa/internal/mocks"
	domainMocks "github.com/InditexTech/gh-sherpa/internal/mocks/domain"
	"github.com/InditexTech/gh-sherpa/internal/use_cases"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type CreatePullRequestExecutionTestSuite struct {
	suite.Suite
	defaultBranchName       string
	uc                      use_cases.CreatePullRequest
	gitProvider             *domainFakes.FakeGitProvider
	issueTrackerProvider    *domainFakes.FakeIssueTrackerProvider
	userInteractionProvider *domainMocks.MockUserInteractionProvider
	pullRequestProvider     *domainFakes.FakePullRequestProvider
	branchProvider          *domainFakes.FakeBranchProvider
	repositoryProvider      *domainFakes.FakeRepositoryProvider
}

type CreateGithubPullRequestExecutionTestSuite struct {
	CreatePullRequestExecutionTestSuite
}

func TestCreateGitHubPullRequestExecutionTestSuite(t *testing.T) {
	suite.Run(t, new(CreateGithubPullRequestExecutionTestSuite))
}

func (s *CreateGithubPullRequestExecutionTestSuite) SetupSuite() {
	s.defaultBranchName = "feature/GH-1-sample-issue"
}

func (s *CreateGithubPullRequestExecutionTestSuite) SetupSubTest() {
	s.gitProvider = domainFakes.NewFakeGitProvider()
	s.gitProvider.AddLocalBranches(s.defaultBranchName)
	s.gitProvider.AddRemoteBranches(s.defaultBranchName)

	s.issueTrackerProvider = domainFakes.NewFakeIssueTrackerProvider()
	issue1 := domainFakes.NewFakeIssue("1", issue_types.Feature, domain.IssueTrackerTypeGithub)
	s.issueTrackerProvider.AddIssue(issue1)
	issue3 := domainFakes.NewFakeIssue("3", issue_types.Documentation, domain.IssueTrackerTypeGithub)
	s.issueTrackerProvider.AddIssue(issue3)
	issue6 := domainFakes.NewFakeIssue("6", issue_types.Refactoring, domain.IssueTrackerTypeGithub)
	s.issueTrackerProvider.AddIssue(issue6)

	s.userInteractionProvider = s.initializeUserInteractionProvider()
	s.pullRequestProvider = domainFakes.NewFakePullRequestProvider()

	s.branchProvider = domainFakes.NewFakeBranchProvider()
	s.branchProvider.SetBranchName(s.defaultBranchName)

	s.repositoryProvider = domainFakes.NewRepositoryProvider()

	defaultConfig := use_cases.CreatePullRequestConfiguration{
		IsInteractive:   true,
		CloseIssue:      true,
		FetchFromOrigin: true,
		DraftPR:         true,
	}
	s.uc = use_cases.CreatePullRequest{
		Cfg:                     defaultConfig,
		Git:                     s.gitProvider,
		IssueTrackerProvider:    s.issueTrackerProvider,
		UserInteractionProvider: s.userInteractionProvider,
		PullRequestProvider:     s.pullRequestProvider,
		BranchProvider:          s.branchProvider,
		RepositoryProvider:      s.repositoryProvider,
	}
}

func (s *CreateGithubPullRequestExecutionTestSuite) TestCreatePullRequestExecution() {
	s.Run("should error if could not get git repository", func() {
		s.repositoryProvider.Repository = nil

		_, err := s.uc.Execute()

		s.ErrorIs(err, domainFakes.ErrRepositoryNotFound)
	})

	s.Run("should error if could not get current branch", func() {
		s.gitProvider.CurrentBranch = ""

		_, err := s.uc.Execute()

		s.ErrorContains(err, "could not get the current branch name")
		s.False(s.pullRequestProvider.HasPullRequestForBranch(s.gitProvider.CurrentBranch))
	})

	s.Run("should error if no issue could be identified", func() {
		branchName := "branch-with-no-issue-name"

		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		expectedError := fmt.Sprintf("could not find an issue identifier in the current branch named %s", branchName)
		s.EqualError(err, expectedError)
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should exit if user does not confirm current branch", func() {
		s.gitProvider.CurrentBranch = s.defaultBranchName

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation(mock.Anything, mock.Anything).Return(false, nil).Once()

		_, err := s.uc.Execute()

		s.NoError(err)
		s.False(s.pullRequestProvider.HasPullRequestForBranch(s.defaultBranchName))
	})

	s.Run("should return error if pr already exists", func() {
		branchName := "feature/GH-3-pull-request-sample"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.pullRequestProvider.AddPullRequest(branchName, domain.PullRequest{})
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.ErrorContains(err, "pull request")
		s.ErrorContains(err, "already exists")
	})

	s.Run("should not ask the user for branch confirmation if default flag is used", func() {
		branchName := "feature/GH-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)
		s.uc.Cfg.IsInteractive = false

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertNotCalled(s.T(), "AskUserForConfirmation")
	})

	s.Run("should create and push empty commit if remote branch nor pull request exists", func() {
		branchName := "feature/GH-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.NoError(err)
	})

	s.Run("should return error if remote branch already exists", func() {
		branchName := "feature/GH-1-sample-issue"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.ErrorContains(err, "could not push to remote branch "+branchName)
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should exit if user does not confirm the commit push when default flag is not used", func() {
		branchName := "feature/GH-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)
		s.gitProvider.CommitsToPush[branchName] = []string{"commit 1", "commit 2"}

		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to continue pushing all pending commits in this branch and create the pull request", true).Return(false, nil).Once()

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should push pending commits and create pull request without prompting when default flag is used", func() {
		branchName := "feature/GH-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)
		s.gitProvider.CommitsToPush[branchName] = []string{"commit 1", "commit 2"}
		s.uc.Cfg.IsInteractive = false

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertNotCalled(s.T(), "AskUserForConfirmation")
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should error if could not create empty commit", func() {
		s.gitProvider.ResetRemoteBranches()
		s.gitProvider.CurrentBranch = s.defaultBranchName
		s.gitProvider.BranchWithCommitError = []string{s.defaultBranchName}
		s.branchProvider.SetBranchName(s.defaultBranchName)

		_, err := s.uc.Execute()

		s.ErrorIs(err, domainFakes.ErrGetCommitsToPush)
	})

	s.Run("should error if could not push branch", func() {
		s.gitProvider.ResetRemoteBranches()
		s.gitProvider.CurrentBranch = s.defaultBranchName
		s.branchProvider.SetBranchName(s.defaultBranchName)
		s.gitProvider.BranchWithPushError = []string{s.defaultBranchName}

		_, err := s.uc.Execute()

		s.ErrorContains(err, "could not push to remote branch "+s.defaultBranchName)
	})

	s.Run("should error if could not create pull request", func() {
		branchName := "feature/GH-6-with-no-remote-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.LocalBranches = append(s.gitProvider.LocalBranches, branchName)
		s.pullRequestProvider.PullRequestsWithErrors = []string{branchName}
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.ErrorContains(err, "could not create the pull request because")
	})

	s.Run("should checkout local branch if branch exists and user confirms branch usage without default flag and issue flag", func() {
		s.gitProvider.ResetRemoteBranches()
		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(true, nil).Once()

		s.uc.Cfg.IssueID = "1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
	})

	s.Run("should reuse existing branch when using default and issue flags in non-interactive mode", func() {
		s.gitProvider.ResetRemoteBranches()
		s.uc.Cfg.IsInteractive = false
		s.uc.Cfg.IssueID = "1"

		_, err := s.uc.Execute()

		s.NoError(err)
	})

	s.Run("should reuse issue-only branch with an explicit issue ID", func() {
		branchName := "feature/GH-1"
		s.gitProvider.ResetLocalBranches()
		s.gitProvider.ResetRemoteBranches()
		s.gitProvider.AddLocalBranches("feature/GH-10", "feature/GH-10-other-issue", branchName)
		s.uc.Cfg.IsInteractive = false
		s.uc.Cfg.IssueID = "1"

		result, err := s.uc.Execute()

		s.Require().NoError(err)
		s.Equal(branchName, result.BranchName)
		s.Equal(branchName, s.gitProvider.CurrentBranch)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))
		s.NotContains(s.gitProvider.LocalBranches, s.defaultBranchName)
	})

	s.Run("should error if branch already exists when using no-use-existing-branch flag", func() {
		s.uc.Cfg.IsInteractive = false
		s.uc.Cfg.IssueID = "1"
		s.uc.Cfg.NoUseExistingBranch = true

		_, err := s.uc.Execute()

		s.ErrorContains(err, "the branch feature/GH-1-sample-issue already exists")
		s.uc.Cfg.NoUseExistingBranch = false
	})

	s.Run("should return error if remote branch already exists when using issue flags", func() {
		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(false, nil).Once()

		s.uc.Cfg.IssueID = "1"

		_, err := s.uc.Execute()

		s.ErrorContains(err, use_cases.ErrRemoteBranchAlreadyExists("feature/GH-1-sample-issue").Error())
		s.userInteractionProvider.AssertExpectations(s.T())
		s.False(s.pullRequestProvider.HasPullRequestForBranch(s.gitProvider.CurrentBranch))
	})

	s.Run("should create new branch name if user doesn't confirm default branch name when using issue flags", func() {
		s.gitProvider.LocalBranches = []string{"main", "develop"}
		s.gitProvider.RemoteBranches = []string{"main", "develop"}

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to continue?", true).Return(true, nil).Once()

		s.uc.Cfg.IssueID = "1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
	})

	s.Run("should return error if user doesn't confirm branch name when using issue flags", func() {
		s.gitProvider.LocalBranches = []string{"main", "develop"}
		s.gitProvider.RemoteBranches = []string{"main", "develop"}

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to continue?", true).Return(false, nil).Once()

		s.uc.Cfg.IssueID = "1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
		s.False(s.pullRequestProvider.HasPullRequestForBranch(s.gitProvider.CurrentBranch))
	})

	s.Run("should checkout branch if user confirms branch usage with issue flag and no default flag", func() {
		s.gitProvider.ResetRemoteBranches()

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(true, nil).Once()

		s.uc.Cfg.IssueID = "1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
	})

	s.Run("should not error if pull request is created correctly", func() {
		s.gitProvider.RemoteBranches = []string{"main", "develop"}
		branchName := "feature/GH-1-sample-issue"
		s.gitProvider.CurrentBranch = branchName

		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should create branch and pull request if local branch doesn't exists with issue flag", func() {
		s.gitProvider.ResetLocalBranches()
		s.gitProvider.ResetRemoteBranches()

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.SelectOrInputPrompt)
		s.userInteractionProvider.EXPECT().SelectOrInputPrompt("Label 'kind/feature' found. What type of branch name do you want to create?", []string{"feature", "other"}, mock.Anything, true).Return(nil).Once()
		s.userInteractionProvider.EXPECT().SelectOrInput("additional description (optional). Truncate to 29 chars", []string{}, mock.Anything, false).Return(nil).Once()
		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(true, nil).Once()
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to continue?", true).Return(true, nil).Once()

		s.uc.Cfg.IssueID = "1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(s.gitProvider.CurrentBranch))
	})

	s.Run("should create pull request with no close issue flag", func() {
		branchName := "feature/GH-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		s.uc.Cfg.CloseIssue = false

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should return error if template file does not exist", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/GH-3-template-test"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		// Set invalid template path
		s.uc.Cfg.TemplatePath = "non_existent_template.md"

		_, err := s.uc.Execute()

		// Should error early with template not found error
		s.Error(err)
		s.Contains(err.Error(), "template file does not exist")
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should work with relative template path", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/GH-3-relative-path-template"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		// Usar una ruta relativa
		s.uc.Cfg.TemplatePath = "testdata/test_template.md"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))

		// Verificar contenido del PR
		body, exists := s.pullRequestProvider.GetPullRequestForBranchBody(branchName)
		s.True(exists)
		s.Contains(body, "This is a test PR template")
	})

	s.Run("should work with absolute template path", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/GH-3-absolute-path-template"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		// Usar una ruta absoluta
		dir, _ := os.Getwd()
		s.uc.Cfg.TemplatePath = filepath.Join(dir, "testdata", "test_template.md")

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))

		// Verificar contenido del PR
		body, exists := s.pullRequestProvider.GetPullRequestForBranchBody(branchName)
		s.True(exists)
		s.Contains(body, "This is a test PR template")
	})

	s.Run("should create pull request with template content", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/GH-3-valid-template"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		// Set valid template path and disable CloseIssue flag to use "Related to" instead of "Closes"
		dir, _ := os.Getwd()
		templatePath := filepath.Join(dir, "testdata", "test_template.md")
		s.uc.Cfg.TemplatePath = templatePath
		s.uc.Cfg.CloseIssue = false

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))

		// Verify PR body content
		body, exists := s.pullRequestProvider.GetPullRequestForBranchBody(branchName)
		s.True(exists)
		s.Contains(body, "Related to #3")    // Issue reference appears first
		s.Contains(body, "Template Content") // Template content follows
		s.Contains(body, "This is a test PR template")
	})

	s.Run("should use the pr body file when a pr title is also set", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/GH-3-title-and-body-file"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		bodyFile := filepath.Join(s.T().TempDir(), "body.md")
		s.Require().NoError(os.WriteFile(bodyFile, []byte("Closes #3\n\nBody from file"), 0o600))
		s.uc.Cfg.PRTitle = "fix: custom title"
		s.uc.Cfg.PRBody = "body from flag"
		s.uc.Cfg.PRBodyFile = bodyFile

		_, err := s.uc.Execute()

		s.NoError(err)
		pr := s.pullRequestProvider.PullRequests[branchName]
		s.Require().NotNil(pr)
		s.Equal("fix: custom title", pr.Title)
		s.Equal("Closes #3\n\nBody from file", pr.Body)
	})

	s.Run("should use the pr body file and the issue title when no pr title is set", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/GH-3-body-file-only"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		bodyFile := filepath.Join(s.T().TempDir(), "body.md")
		s.Require().NoError(os.WriteFile(bodyFile, []byte("Body from file"), 0o600))
		s.uc.Cfg.PRBodyFile = bodyFile

		_, err := s.uc.Execute()

		s.NoError(err)
		body, exists := s.pullRequestProvider.GetPullRequestForBranchBody(branchName)
		s.True(exists)
		s.Equal("Body from file", body)
	})

	s.Run("should use the pr body flag when a pr title is set without a body file", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/GH-3-title-and-body-flag"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		s.uc.Cfg.PRTitle = "fix: custom title"
		s.uc.Cfg.PRBody = "body from flag"

		_, err := s.uc.Execute()

		s.NoError(err)
		body, exists := s.pullRequestProvider.GetPullRequestForBranchBody(branchName)
		s.True(exists)
		s.Equal("body from flag", body)
	})

	s.Run("should error if the pr body file cannot be read when a pr title is set", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/GH-3-title-and-missing-body-file"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		s.uc.Cfg.PRTitle = "fix: custom title"
		s.uc.Cfg.PRBodyFile = filepath.Join(s.T().TempDir(), "missing.md")

		_, err := s.uc.Execute()

		s.ErrorContains(err, "failed to read --pr-body-file")
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should error if could not get issue", func() {
		branchName := "feature/GH-6-with-no-remote-branch"
		s.gitProvider.CurrentBranch = branchName
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.Error(err)
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})
}

func (s *CreateGithubPullRequestExecutionTestSuite) TestCreatePullRequestDryRun() {
	const branchName = "feature/GH-3-dry-run"

	s.Run("should only report the plan if the branch does not exist", func() {
		s.uc.Cfg.DryRun = true
		s.uc.Cfg.IssueID = "3"
		s.branchProvider.SetBranchName(branchName)

		output := captureStdout(s.T(), func() {
			result, err := s.uc.Execute()
			s.NoError(err)
			s.Equal(branchName, result.BranchName)
		})

		s.Contains(output, "Would create branch")
		s.Contains(output, "Would create PR")
		s.userInteractionProvider.AssertNotCalled(s.T(), "AskUserForConfirmation", mock.Anything, mock.Anything)
		s.Equal("main", s.gitProvider.CurrentBranch)
		s.False(s.gitProvider.BranchExists(branchName))
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should not switch to, commit on or push an existing branch", func() {
		s.uc.Cfg.DryRun = true
		s.uc.Cfg.IsInteractive = false
		s.uc.Cfg.IssueID = "3"
		s.gitProvider.AddLocalBranches(branchName)

		output := captureStdout(s.T(), func() {
			_, err := s.uc.Execute()
			s.NoError(err)
		})

		s.NotContains(output, "Would create branch")
		s.NotContains(output, "Would push pending commits")
		s.Contains(output, "Would create PR")
		s.Equal("main", s.gitProvider.CurrentBranch)
		s.False(s.gitProvider.RemoteBranchExists(branchName))
		s.Empty(s.gitProvider.CommitsToPush[branchName])
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should report the pending commits it would push", func() {
		s.uc.Cfg.DryRun = true
		s.uc.Cfg.IsInteractive = false
		s.uc.Cfg.IssueID = "3"
		s.gitProvider.AddLocalBranches(branchName)
		s.gitProvider.CommitsToPush[branchName] = []string{"commit 1"}

		output := captureStdout(s.T(), func() {
			_, err := s.uc.Execute()
			s.NoError(err)
		})

		s.Contains(output, "Would push pending commits")
		s.False(s.gitProvider.RemoteBranchExists(branchName))
	})

	s.Run("should not commit nor push when using the current branch", func() {
		s.uc.Cfg.DryRun = true
		s.uc.Cfg.IsInteractive = false
		s.gitProvider.AddLocalBranches(branchName)
		s.gitProvider.CurrentBranch = branchName

		output := captureStdout(s.T(), func() {
			_, err := s.uc.Execute()
			s.NoError(err)
		})

		s.NotContains(output, "Would create branch")
		s.Contains(output, "Would create PR")
		s.False(s.gitProvider.RemoteBranchExists(branchName))
		s.Empty(s.gitProvider.CommitsToPush[branchName])
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should print only JSON when there are pending commits", func() {
		s.uc.Cfg.DryRun = true
		s.uc.Cfg.IsInteractive = false
		s.uc.Cfg.OutputFormat = "json"
		s.uc.Cfg.IssueID = "3"
		s.gitProvider.AddLocalBranches(branchName)
		s.gitProvider.CommitsToPush[branchName] = []string{"commit 1"}

		output := captureStdout(s.T(), func() {
			_, err := s.uc.Execute()
			s.NoError(err)
		})

		s.JSONEq(`{"branch":"feature/GH-3-dry-run","pr_url":"","draft":true}`, output)
	})

	s.Run("should error if the remote branch already exists", func() {
		s.uc.Cfg.DryRun = true
		s.uc.Cfg.IsInteractive = false
		s.uc.Cfg.IssueID = "3"

		s.gitProvider.AddRemoteBranches("feature/custom-name")
		s.branchProvider.SetBranchName("feature/custom-name")

		_, err := s.uc.Execute()

		s.ErrorContains(err, use_cases.ErrRemoteBranchAlreadyExists("feature/custom-name").Error())
		s.False(s.gitProvider.BranchExists("feature/custom-name"))
	})

	s.Run("should error if the local branch to create already exists", func() {
		s.uc.Cfg.DryRun = true
		s.uc.Cfg.IsInteractive = false
		s.uc.Cfg.IssueID = "3"

		s.gitProvider.AddLocalBranches("feature/custom-name")
		s.branchProvider.SetBranchName("feature/custom-name")

		_, err := s.uc.Execute()

		s.ErrorContains(err, "a local branch with the name feature/custom-name already exists")
	})
}

func (s *CreateGithubPullRequestExecutionTestSuite) initializeUserInteractionProvider() *domainMocks.MockUserInteractionProvider {
	userInteractionProvider := &domainMocks.MockUserInteractionProvider{}

	userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(true, nil).Maybe()
	userInteractionProvider.EXPECT().SelectOrInputPrompt("Label 'kind/feature' found. What type of branch name do you want to create?", []string{"feature", "other"}, mock.Anything, true).Return(nil).Maybe()
	userInteractionProvider.EXPECT().SelectOrInput(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	return userInteractionProvider
}

type CreateJiraPullRequestExecutionTestSuite struct {
	CreatePullRequestExecutionTestSuite
	getConfigFile func() (config.ConfigFile, error)
}

func TestCreateJiraPullRequestExecutionTestSuite(t *testing.T) {
	suite.Run(t, new(CreateJiraPullRequestExecutionTestSuite))
}

func (s *CreateJiraPullRequestExecutionTestSuite) SetupSuite() {
	s.defaultBranchName = "feature/PROJECTKEY-1-sample-issue"
}

func (s *CreateJiraPullRequestExecutionTestSuite) SetupTest() {
	s.getConfigFile = config.GetConfigFile
	dir, _ := os.Getwd()
	path := filepath.Join(dir, "testdata")
	config.GetConfigFile = func() (config.ConfigFile, error) {
		return config.ConfigFile{
			Path: path,
			Name: "config",
			Type: "yml",
		}, nil
	}
}

func (s *CreateJiraPullRequestExecutionTestSuite) TeardownTest() {
	config.GetConfigFile = s.getConfigFile
}

func (s *CreateJiraPullRequestExecutionTestSuite) SetupSubTest() {
	s.gitProvider = domainFakes.NewFakeGitProvider()
	s.gitProvider.AddLocalBranches(s.defaultBranchName)
	s.gitProvider.AddRemoteBranches(s.defaultBranchName)

	s.issueTrackerProvider = domainFakes.NewFakeIssueTrackerProvider()
	issue1 := domainFakes.NewFakeIssue("PROJECTKEY-1", issue_types.Feature, domain.IssueTrackerTypeJira)
	s.issueTrackerProvider.AddIssue(issue1)
	issue3 := domainFakes.NewFakeIssue("PROJECTKEY-3", issue_types.Documentation, domain.IssueTrackerTypeJira)
	s.issueTrackerProvider.AddIssue(issue3)
	issue6 := domainFakes.NewFakeIssue("PROJECTKEY-6", issue_types.Refactoring, domain.IssueTrackerTypeJira)
	s.issueTrackerProvider.AddIssue(issue6)

	s.userInteractionProvider = s.initializeUserInteractionProvider()
	s.pullRequestProvider = domainFakes.NewFakePullRequestProvider()

	s.branchProvider = domainFakes.NewFakeBranchProvider()
	s.branchProvider.SetBranchName(s.defaultBranchName)

	s.repositoryProvider = domainFakes.NewRepositoryProvider()

	defaultConfig := use_cases.CreatePullRequestConfiguration{
		IsInteractive:   true,
		CloseIssue:      true,
		FetchFromOrigin: true,
		DraftPR:         true,
	}
	s.uc = use_cases.CreatePullRequest{
		Cfg:                     defaultConfig,
		Git:                     s.gitProvider,
		IssueTrackerProvider:    s.issueTrackerProvider,
		UserInteractionProvider: s.userInteractionProvider,
		PullRequestProvider:     s.pullRequestProvider,
		BranchProvider:          s.branchProvider,
		RepositoryProvider:      s.repositoryProvider,
	}
}

func (s *CreateJiraPullRequestExecutionTestSuite) TestCreatePullRequestExecution() {
	s.Run("should error if could not get git repository", func() {
		s.repositoryProvider.Repository = nil

		_, err := s.uc.Execute()

		s.ErrorIs(err, domainFakes.ErrRepositoryNotFound)
	})

	s.Run("should error if could not get current branch", func() {
		s.gitProvider.CurrentBranch = ""

		_, err := s.uc.Execute()

		s.ErrorContains(err, "could not get the current branch name")
		s.False(s.pullRequestProvider.HasPullRequestForBranch(s.gitProvider.CurrentBranch))
	})

	s.Run("should error if no issue could be identified", func() {
		branchName := "branch-with-no-issue-name"

		s.gitProvider.CurrentBranch = branchName

		_, err := s.uc.Execute()

		expectedError := fmt.Sprintf("could not find an issue identifier in the current branch named %s", branchName)
		s.EqualError(err, expectedError)
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should exit if user does not confirm current branch", func() {
		s.gitProvider.CurrentBranch = s.defaultBranchName

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation(mock.Anything, mock.Anything).Return(false, nil).Once()

		_, err := s.uc.Execute()

		s.NoError(err)
		s.False(s.pullRequestProvider.HasPullRequestForBranch(s.defaultBranchName))
	})

	s.Run("should return error if pr already exists", func() {
		branchName := "feature/PROJECTKEY-3-pull-request-sample"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.pullRequestProvider.AddPullRequest(branchName, domain.PullRequest{})
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.ErrorContains(err, "pull request")
		s.ErrorContains(err, "already exists")
	})

	s.Run("should not ask the user for branch confirmation if default flag is used", func() {
		branchName := "feature/PROJECTKEY-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)
		s.uc.Cfg.IsInteractive = false

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertNotCalled(s.T(), "AskUserForConfirmation")
	})

	s.Run("should create and push empty commit if remote branch does not exists", func() {
		branchName := "feature/PROJECTKEY-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.NoError(err)
	})

	s.Run("should return error if remote branch already exists", func() {
		branchName := "feature/PROJECTKEY-1-sample-issue"
		s.gitProvider.CurrentBranch = branchName
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.ErrorContains(err, "could not push to remote branch "+branchName)
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should exit if user does not confirm the commit push when default flag is not used", func() {
		branchName := "feature/PROJECTKEY-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)
		s.gitProvider.CommitsToPush[branchName] = []string{"commit 1", "commit 2"}

		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to continue pushing all pending commits in this branch and create the pull request", true).Return(false, nil).Once()

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should push pending commits and create pull request without prompting when default flag is used", func() {
		branchName := "feature/PROJECTKEY-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)
		s.gitProvider.CommitsToPush[branchName] = []string{"commit 1", "commit 2"}
		s.uc.Cfg.IsInteractive = false

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertNotCalled(s.T(), "AskUserForConfirmation")
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should error if could not create empty commit", func() {
		s.gitProvider.ResetRemoteBranches()
		s.gitProvider.CurrentBranch = s.defaultBranchName
		s.gitProvider.BranchWithCommitError = []string{s.defaultBranchName}
		s.branchProvider.SetBranchName(s.defaultBranchName)

		_, err := s.uc.Execute()

		s.ErrorIs(err, domainFakes.ErrGetCommitsToPush)
	})

	s.Run("should error if could not push branch", func() {
		s.gitProvider.BranchWithPushError = []string{s.defaultBranchName}
		s.gitProvider.ResetRemoteBranches()
		s.gitProvider.CurrentBranch = s.defaultBranchName
		s.branchProvider.SetBranchName(s.defaultBranchName)

		_, err := s.uc.Execute()

		s.ErrorContains(err, "could not push to remote branch "+s.defaultBranchName)
	})

	s.Run("should error if could not create pull request", func() {
		branchName := "feature/PROJECTKEY-6-with-no-remote-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.LocalBranches = append(s.gitProvider.LocalBranches, branchName)
		s.pullRequestProvider.PullRequestsWithErrors = []string{branchName}
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.ErrorContains(err, "could not create the pull request because")
	})

	s.Run("should checkout local branch if branch exists and user confirms branch usage without default flag and issue flag", func() {
		s.gitProvider.ResetRemoteBranches()

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(true, nil).Once()

		s.uc.Cfg.IssueID = "PROJECTKEY-1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
	})

	s.Run("should reuse existing branch when using default and issue flags in non-interactive mode", func() {
		s.gitProvider.ResetRemoteBranches()
		s.uc.Cfg.IssueID = "PROJECTKEY-1"
		s.uc.Cfg.IsInteractive = false

		_, err := s.uc.Execute()

		s.NoError(err)
	})

	s.Run("should error if branch already exists when using no-use-existing-branch flag", func() {
		s.uc.Cfg.IssueID = "PROJECTKEY-1"
		s.uc.Cfg.IsInteractive = false
		s.uc.Cfg.NoUseExistingBranch = true

		_, err := s.uc.Execute()

		s.ErrorContains(err, "the branch feature/PROJECTKEY-1-sample-issue already exists")
		s.uc.Cfg.NoUseExistingBranch = false
	})

	s.Run("should return error if remote branch already exists when using issue flags", func() {
		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(false, nil).Once()

		s.uc.Cfg.IssueID = "PROJECTKEY-1"

		_, err := s.uc.Execute()

		s.ErrorContains(err, use_cases.ErrRemoteBranchAlreadyExists("feature/PROJECTKEY-1-sample-issue").Error())
		s.userInteractionProvider.AssertExpectations(s.T())
		s.False(s.pullRequestProvider.HasPullRequestForBranch(s.gitProvider.CurrentBranch))
	})

	s.Run("should create new branch name if user doesn't confirm default branch name when using issue flags", func() {
		s.gitProvider.LocalBranches = []string{"main", "develop"}
		s.gitProvider.RemoteBranches = []string{"main", "develop"}

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to continue?", true).Return(true, nil).Once()

		s.uc.Cfg.IssueID = "PROJECTKEY-1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
	})

	// TODO: Review test description
	s.Run("should return error if user doesn't confirm branch name when using issue flags", func() {
		s.gitProvider.LocalBranches = []string{"main", "develop"}
		s.gitProvider.RemoteBranches = []string{"main", "develop"}

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to continue?", true).Return(false, nil).Once()

		s.uc.Cfg.IssueID = "PROJECTKEY-1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
		s.False(s.pullRequestProvider.HasPullRequestForBranch(s.gitProvider.CurrentBranch))
	})

	s.Run("should checkout branch if user confirms branch usage with issue flag and no default flag", func() {
		s.gitProvider.ResetRemoteBranches()

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(true, nil).Once()

		s.uc.Cfg.IssueID = "PROJECTKEY-1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.userInteractionProvider.AssertExpectations(s.T())
	})

	s.Run("should not error if pull request is created correctly", func() {
		s.gitProvider.RemoteBranches = []string{"main", "develop"}
		s.gitProvider.CurrentBranch = "feature/PROJECTKEY-1-sample-issue"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(s.gitProvider.CurrentBranch))
	})

	s.Run("should create branch and pull request if local branch doesn't exists with issue flag", func() {
		s.gitProvider.ResetLocalBranches()
		s.gitProvider.ResetRemoteBranches()

		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.SelectOrInputPrompt)
		s.userInteractionProvider.EXPECT().SelectOrInputPrompt("Issue type 'feature' found. What type of branch name do you want to create?", []string{"feature", "other"}, mock.Anything, true).Return(nil).Once()
		s.userInteractionProvider.EXPECT().SelectOrInput("additional description (optional). Truncate to 21 chars", []string{}, mock.Anything, false).Return(nil).Once()
		mocks.UnsetExpectedCall(&s.userInteractionProvider.Mock, s.userInteractionProvider.AskUserForConfirmation)
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(true, nil).Once()
		s.userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to continue?", true).Return(true, nil).Once()

		s.uc.Cfg.IssueID = "PROJECTKEY-1"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(s.gitProvider.CurrentBranch))
	})

	s.Run("should create pull request with no close issue flag", func() {
		branchName := "feature/PROJECTKEY-3-local-branch"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		s.expectNoPrFound()

		s.uc.Cfg.CloseIssue = false

		_, err := s.uc.Execute()

		s.NoError(err)
	})

	s.Run("should return error if template file does not exist", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/PROJECTKEY-3-template-test"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		// Set invalid template path
		s.uc.Cfg.TemplatePath = "non_existent_template.md"

		_, err := s.uc.Execute()

		// Should error early with template not found error
		s.Error(err)
		s.Contains(err.Error(), "template file does not exist")
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})

	s.Run("should work with relative template path", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/PROJECTKEY-3-relative-path-template"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		s.uc.Cfg.TemplatePath = "testdata/test_template.md"

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))

		body, exists := s.pullRequestProvider.GetPullRequestForBranchBody(branchName)
		s.True(exists)
		s.Contains(body, "This is a test PR template")
	})

	s.Run("should work with absolute template path", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/PROJECTKEY-3-absolute-path-template"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		dir, _ := os.Getwd()
		s.uc.Cfg.TemplatePath = filepath.Join(dir, "testdata", "test_template.md")

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))

		body, exists := s.pullRequestProvider.GetPullRequestForBranchBody(branchName)
		s.True(exists)
		s.Contains(body, "This is a test PR template")
	})

	s.Run("should create pull request with template content for Jira issue", func() {
		s.gitProvider.ResetRemoteBranches()
		branchName := "feature/PROJECTKEY-3-valid-template"
		s.gitProvider.CurrentBranch = branchName
		s.gitProvider.AddLocalBranches(branchName)
		s.branchProvider.SetBranchName(branchName)

		// Set valid template path
		dir, _ := os.Getwd()
		templatePath := filepath.Join(dir, "testdata", "test_template.md")
		s.uc.Cfg.TemplatePath = templatePath

		_, err := s.uc.Execute()

		s.NoError(err)
		s.True(s.pullRequestProvider.HasPullRequestForBranch(branchName))

		// Verify PR body content
		body, exists := s.pullRequestProvider.GetPullRequestForBranchBody(branchName)
		s.True(exists)
		s.Contains(body, "Relates to [PROJECTKEY-3]") // Issue reference appears first
		s.Contains(body, "Template Content")          // Template content follows
		s.Contains(body, "This is a test PR template")
	})

	s.Run("should error if could not get issue", func() {
		branchName := "feature/PROJECTKEY-6-with-no-remote-branch"
		s.gitProvider.CurrentBranch = branchName
		s.branchProvider.SetBranchName(branchName)

		_, err := s.uc.Execute()

		s.Error(err)
		s.False(s.pullRequestProvider.HasPullRequestForBranch(branchName))
	})
}

func (s *CreateJiraPullRequestExecutionTestSuite) expectNoPrFound() {
	branch := s.gitProvider.CurrentBranch
	if pr := s.pullRequestProvider.PullRequests[branch]; pr != nil {
		s.Failf("pull request exists for branch %s", branch)
	}
}

func (s *CreateJiraPullRequestExecutionTestSuite) initializeUserInteractionProvider() *domainMocks.MockUserInteractionProvider {
	userInteractionProvider := &domainMocks.MockUserInteractionProvider{}

	userInteractionProvider.EXPECT().AskUserForConfirmation("Do you want to use this branch to create the pull request", true).Return(true, nil).Maybe()
	userInteractionProvider.EXPECT().SelectOrInputPrompt("Issue type 'feature' found. What type of branch name do you want to create?", []string{"feature", "other"}, mock.Anything, true).Return(nil).Maybe()
	userInteractionProvider.EXPECT().SelectOrInput(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

	return userInteractionProvider
}
