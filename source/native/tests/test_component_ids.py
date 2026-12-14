"""Every RHMI component id is used once per app.

iDrive restarts when a screen opens whose component id also exists on another screen of the same app.
"""
from collections import Counter
from pathlib import Path
import tempfile
import unittest
import xml.etree.ElementTree as ET

SOURCE = Path(__file__).resolve().parents[2]
MANIFESTS = sorted((SOURCE / "native" / "manifests").glob("*.xml")) + \
    sorted((SOURCE / "fullscreen" / "native" / "generated").glob("*.xml"))


def duplicate_ids(path):
    found = {}
    for app in ET.parse(path).getroot().iter("pluginApp"):
        ids = Counter(component.get("id") for components in app.iter("components") for component in components)
        repeated = sorted(key for key, count in ids.items() if key and count > 1)
        if repeated:
            found[app.get("id", path.stem)] = repeated
    return found


class ComponentIdsTest(unittest.TestCase):
    def test_manifests_were_found(self):
        self.assertTrue(any(path.name == "ShiftDeck.xml" for path in MANIFESTS))

    def test_component_ids_are_unique_per_app(self):
        for path in MANIFESTS:
            with self.subTest(manifest=path.name):
                self.assertEqual(duplicate_ids(path), {})

    def test_the_check_sees_a_duplicate(self):
        text = ('<pluginApps><pluginApp id="x"><hmiStates>'
                '<hmiState id="1"><components><button id="310"/></components></hmiState>'
                '<hmiState id="2"><components><label id="310"/></components></hmiState>'
                '</hmiStates></pluginApp></pluginApps>')
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "Sample.xml"
            path.write_text(text)
            self.assertEqual(duplicate_ids(path), {"x": ["310"]})


if __name__ == "__main__":
    unittest.main()
