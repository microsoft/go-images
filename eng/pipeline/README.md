# go-images build pipelines

This directory contains the Azure DevOps build pipelines for the go-images repository.

A code generator turns the `*.gen.yml` files into the actual `*.yml` files that Azure DevOps uses.
See [`eng/ci-tools/README.md`](../ci-tools/README.md) for more information about the code generator.

See [Azure Pipelines YAML style](https://github.com/microsoft/go-infra/blob/main/docs/pipeline-yml-style.md) for more information about how these pipelines are written.

## Rolling image publication

The official pipeline accepts `public/` (the default) and `dev/`.
Use `dev/` for an official pipeline dry run.
The unofficial pipeline accepts only `dev/` and uses the test ACR.

Leave `sourceBuildPipelineRunId` at its default, `0`, to use images built in the current run.
To reuse images, enter the earlier build ID.
Azure DevOps validates these parameters during template expansion, before scheduling any jobs.

When reusing an earlier run, open **Stages to run** on the second page of **Run pipeline** and clear **Build**.
Under **Variables**, also remove `build` from `stages` so **Publish** can run without the post-build stage.
