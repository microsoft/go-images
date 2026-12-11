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

When reusing an earlier run, remove `build` from `stages`.

### Azure DevOps rollout

The YAML pins `imageBuilder.pathArgs` and `imageBuilder.queueArgs` to empty
values. In both the [official] and [unofficial] pipeline definitions, go to
**Edit > Variables** and clear **Let users override this value when running this
pipeline** for both variables. Save, then confirm neither variable is listed
under **Run pipeline > Variables**. No run is needed for this check.

Clear the overrides even if the [queue-time variable limit] is enabled, since
that policy still allows variables explicitly marked as overridable. Before
enabling the limit for `dnceng/internal`, check with other pipeline owners for
callers that rely on ad hoc variables. This policy applies to the entire project.

[official]: https://dev.azure.com/dnceng/internal/_build?definitionId=1023
[unofficial]: https://dev.azure.com/dnceng/internal/_build?definitionId=1492
[queue-time variable limit]: https://learn.microsoft.com/en-us/azure/devops/pipelines/security/inputs#limit-variables-that-can-be-set-at-queue-time
