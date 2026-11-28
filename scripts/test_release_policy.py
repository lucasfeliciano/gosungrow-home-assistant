import unittest
from release_policy import eligible, require_absent


class ReleasePolicyTest(unittest.TestCase):
    def test_release_matrix(self):
        valid = dict(event="push", ref_type="tag", ref_name="v3.3.15", protected="true", version="3.3.15", reachable=True, validated=True)
        self.assertTrue(eligible(**valid))
        for field, value in [("event", "pull_request"), ("event", "workflow_dispatch"), ("ref_type", "branch"),
                             ("ref_name", "test-security"), ("ref_name", "main"), ("ref_name", "v3.3.14"),
                             ("protected", "false"), ("reachable", False), ("validated", False)]:
            with self.subTest(field=field, value=value):
                self.assertFalse(eligible(**(valid | {field: value})))

    def test_registry_must_prove_absence(self):
        require_absent(404)
        for status in (200, 301, 401, 403, 429, 500, None):
            with self.subTest(status=status), self.assertRaises(RuntimeError):
                require_absent(status)


if __name__ == "__main__":
    unittest.main()
