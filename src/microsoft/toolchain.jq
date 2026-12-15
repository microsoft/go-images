# Reject missing or malformed metadata before rendering it into Dockerfiles.
def require_string($pattern; $message):
  (strings | select(test("\\A(?:" + $pattern + ")\\z"))) // error($message);

# The Microsoft release revision, also used in the Server Core image tag.
def revision:
  .revision | require_string("[0-9]+"; "missing or invalid Microsoft revision");

# The exact output of `GODEBUG=ms_version=1 go version` for a GOOS/GOARCH pair.
def version_output($platform):
  (.version | require_string(
    "[0-9]+\\.[0-9]+(\\.[0-9]+|(beta|rc)[0-9]+)?";
    "invalid Go version"
  )) as $version
  | "go version go\($version)-\(revision)-microsoft \($platform)";
