"""Test for patch 04-no-message-text-in-logs.patch (finding F5), Python part, added in the fix round.

After a download, whatsapp.download_media printed the saved path to standard
output. The path ends in the file name that the sender of the document chose,
so it went to the host's log service. The tool must still return the path.

The bridge's /api/download answer is replaced by a stand-in (unittest.mock), so
no bridge and no WhatsApp account are needed. All values are made up.
"""
import contextlib
import io
import unittest
from unittest import mock

import whatsapp


class DownloadPathNotLoggedTest(unittest.TestCase):
    def test_download_path_not_printed(self):
        name = "made-up-private-contract-4711.pdf"
        path = f"/app/whatsapp-bridge/store/15550001111@s.whatsapp.net/{name}"
        answer = mock.Mock(status_code=200)
        answer.json.return_value = {"success": True, "message": "ok", "filename": name, "path": path}
        out = io.StringIO()
        with mock.patch.object(whatsapp.requests, "post", return_value=answer) as post, \
                contextlib.redirect_stdout(out):
            result = whatsapp.download_media("MADEUP-DL-1", "15550001111@s.whatsapp.net")
        self.assertEqual(result, path, "download_media must still return the saved path")
        self.assertEqual(post.call_count, 1)
        self.assertNotIn(name, out.getvalue(), "the sender-chosen file name was printed to the log")


if __name__ == "__main__":
    unittest.main()
