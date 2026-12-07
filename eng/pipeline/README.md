# go-images build pipelines

This directory contains the Azure DevOps build pipelines for the go-images repository.

A code generator turns the `*.gen.yml` files into the actual `*.yml` files that Azure DevOps uses.
See [`eng/ci-tools/README.md`](../ci-tools/README.md) for more information about the code generator.

See [Azure Pipelines YAML style](https://github.com/microsoft/go-infra/blob/main/docs/pipeline-yml-style.md) for more information about how these pipelines are written.

## Rolling image publication

The official pipeline accepts `public/` (the default), `private/internal/`, and
`dev/`. Use `dev/` for an official pipeline dry run. The unofficial pipeline
accepts only `dev/` and uses the test ACR.

Leave `sourceBuildPipelineRunId` at its default, `$(Build.BuildId)`, to use
images built in the current run. To reuse images, enter the earlier build ID
as a decimal integer from 1 through 2147483647, with no leading zeros or spaces.
Azure validates these parameters during template expansion, before scheduling
any jobs.

The rolling pipelines do not use queue-time values for ImageBuilder arguments.
Before rollout, remove the old override options from both Azure pipeline
definitions. Also verify that Azure DevOps'
[queue-time variable limit] is enabled so users cannot add unapproved variables.

[queue-time variable limit]: https://learn.microsoft.com/en-us/azure/devops/pipelines/security/inputs#limit-variables-that-can-be-set-at-queue-time
