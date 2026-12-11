# These values are rendered into shell and PowerShell commands in Dockerfiles.
def require_string($pattern; $message):
  (strings | select(test("\\A(?:" + $pattern + ")\\z"))) // error($message);

def revision:
  .revision | require_string("[0-9]+"; "missing or invalid Microsoft revision");
def go_version:
  (.version | require_string("[0-9]+\\.[0-9]+(\\.[0-9]+|(beta|rc)[0-9]+)?"; "invalid Go version")) as $v
  | "go\($v)-\(revision)-microsoft";
