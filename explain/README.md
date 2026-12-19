# Explain (about 45 min, Sunday)

You'll have to explain what you did, in your own words, without AI. This
module is how you prepare that, and how you submit.

There are three parts: your notes, a 5-minute recording, and the submission
form.

## 1. Notes: `NOTES.md`

You started this in Setup from [`NOTES.template.md`](NOTES.template.md). By
now it should have:

- **Warm-up**: your answers from Learn 06.
- **Stage 1 and Stage 2**: what you tried first, what worked, what didn't, and
  why your solution works.
- **Three times your AI was wrong, incomplete or stuck**: what it did, what
  you noticed, what you told it, and the commit where it got fixed.
- **Time log**: roughly what you did when.

Keep it short and true. We compare it with your commit history.

## 2. Recording (5 minutes, hard limit)

Record your screen and your voice. Your camera is optional. Talk; don't read
a script. Cover these four things:

1. **The Stage 1 bug, in plain words** (about 1 min). What was wrong in the
   relay, and why did it let you read the note without the key?
2. **Your Stage 1 solution** (about 1–2 min). Open `solutions/stage1` and walk
   through how it works.
3. **Stage 2** (about 1 min). What stopped working, how you found out why, and
   what you did about it. If you didn't finish, explain where you got to and
   what you'd try next.
4. **One time your AI was wrong** (about 1 min), and how you caught it.

Upload it somewhere we can watch without signing in (for example a YouTube
unlisted video, Loom, or a Google Drive link set to "anyone with the link"),
and put the link in `SUBMISSION.md`.

If you're shortlisted, expect to be asked about your work again.

### Practise first

Ask your AI to quiz you on your own solution, as hard as it can. If there's
a line of your code you can't explain, find out what it does before you
record.

## 3. Submit

1. Copy [`SUBMISSION.template.md`](SUBMISSION.template.md) to `SUBMISSION.md`
   at the repo root and fill it in.
2. Run `go run ./cmd/check` and fix anything it flags.
3. Commit and push.
4. By **Monday 10 PM IST**, email your fork's URL to **both**
   vijaychand@exargen.com and pankajv@exargen.com, with the subject
   `Break the Timer: <your name>`. Make sure your fork is public, or that
   they can see it.

Anything you push after the deadline won't be looked at.
