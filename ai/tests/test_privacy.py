import unittest

from app.core.security import mask_pii, unmask_pii


class MaskingTests(unittest.TestCase):
    def test_repeated_values_share_a_placeholder_and_round_trip(self):
        text = "case@example.org +7 (000) 123-45-67 case@example.org 192.0.2.1, бюджет 45000 ₽"
        masked, mapping = mask_pii(text)
        self.assertEqual(masked, "[EMAIL_1] [PHONE_1] [EMAIL_1] [IP_1], бюджет 45000 ₽")
        self.assertEqual(unmask_pii(masked.lower(), mapping), text)
        self.assertEqual(len(mapping), 3)

    def test_masks_are_scoped_to_one_request(self):
        _, first = mask_pii("first@example.org")
        _, second = mask_pii("second@example.org")
        self.assertEqual(unmask_pii("[email_1]", first), "first@example.org")
        self.assertEqual(unmask_pii("[email_1]", second), "second@example.org")
        self.assertEqual(unmask_pii("[email_1]", {}), "[email_1]")

    def test_two_digit_placeholders_keep_their_own_values(self):
        text = " ".join(f"user{i}@example.org" for i in range(12))
        masked, mapping = mask_pii(text)
        self.assertEqual(unmask_pii(masked, mapping), text)
        self.assertEqual(unmask_pii("[EMAIL_10] [EMAIL_1]", mapping), "user9@example.org user0@example.org")
