# Global instructions

## Docker Desktop

Start and stop Docker Desktop only with its own CLI: `docker desktop start` and `docker desktop stop`.

Never run `osascript -e 'quit app "Docker"'` or `killall Docker`. That ends Docker's VM process behind Docker Desktop's back, and the user gets a "Docker Desktop VM stopped unexpectedly" crash dialog. Every such dialog on 3, 14, 15 and 16 November 2026 was a Claude session tidying up this way.

If Docker Desktop was already running when you began, leave it running. If you started it for a task, stop it with `docker desktop stop` when the task is done.
