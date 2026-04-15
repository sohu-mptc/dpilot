### CONTRIBUTING

So you're looking to contribute to Dify - that's awesome, we can't wait to see what you do. As a startup with limited headcount and funding, we have grand ambitions to design the most intuitive workflow for building and managing LLM applications. Any help from the community counts, truly.

We need to be nimble and ship fast given where we are, but we also want to make sure that contributors like you get as smooth an experience at contributing as possible. We've assembled this contribution guide for that purpose, aiming at getting you familiarized with the codebase & how we work with contributors, so you could quickly jump to the fun part.

This guide, like Dify itself, is a constant work in progress. We highly appreciate your understanding if at times it lags behind the actual project, and welcome any feedback for us to improve.

In terms of licensing, please read our short [License](./LICENSE). The community also adheres to the [code of conduct](https://github.com/langgenius/.github/blob/main/CODE_OF_CONDUCT.md).

### Bug reports

> [!IMPORTANT]
> Please make sure to include the following information when submitting a bug report:

- Give your issue a concise, informative title.
- Describe the bug thoroughly—include exact error text and anything else that seems relevant.
- List the exact steps someone else can follow to trigger the problem.
- Explain what should have happened instead.
- Attach **logs** (crucial for backend bugs; grab them with `docker-compose logs`).
- Add screenshots or a short screen-recording if the bug is visual.

How we prioritize:

  | Issue Type                                                   | Priority        |
  | ------------------------------------------------------------ | --------------- |
  | Bugs in core functions (cloud service, cannot login, applications not working, security loopholes) | Critical        |
  | Non-critical bugs, performance boosts                        | Medium Priority |
  | Minor fixes (typos, confusing but working UI)                | Low Priority    |

### Feature requests

> [!NOTE]
> Please make sure to include the following information when submitting a feature request:

- A concise, informative title
- A thorough explanation of the proposed feature
- A real-world scenario that shows why it’s needed
- Any extra background, mock-ups, or screenshots that help illustrate the idea

How we prioritize:

  | Feature Type                                                 | Priority        |
  | ------------------------------------------------------------ | --------------- |
  | High-Priority Features as being labeled by a team member     | High Priority   |
  | Popular feature requests from our [community feedback board](https://github.com/langgenius/dify/discussions/categories/feedbacks) | Medium Priority |
  | Non-core features and minor enhancements                     | Low Priority    |
  | Valuable but not immediate                                   | Future-Feature  |
## Submitting your PR

### Pull Request Process

Before you open a pull request, please start by creating an issue to talk through the changes you’d like to propose.

1. Fork the repository
3. Create a new branch for your changes
4. Please add tests for your changes accordingly
5. Ensure your code passes the existing tests
6. In the PR description, include `fixes #<issue_number>` to automatically close the linked issue once the PR is merged.
7. Get merged! 
### Setup the project

For setting up the project, kindly refer to our detailed [instructions](https://github.com/langgenius/dify/blob/main/api/README.md) in the `README.md` file. 

## Getting Help

If you ever get stuck or get a burning question while contributing, simply shoot your queries our way via the related GitHub issue.
