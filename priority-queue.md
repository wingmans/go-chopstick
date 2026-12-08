# Future feature: priority for GUI downloads

A filing requested from News can currently wait behind automatic EDGAR
downloads. When a user requests an uncached filing from News or the Viewer,
give it priority over automatic downloads and backfills.

Keep a single downloader and the existing SEC request pacing. Let the active
download finish, then pick up the oldest queued GUI request. Resume automatic
downloads when the GUI queue is empty. Cached filings should open immediately.

To verify the behavior, queue a batch of automatic downloads and request an
uncached filing from the GUI while a download is active. The GUI request
should run next, then the automatic downloads should resume.
