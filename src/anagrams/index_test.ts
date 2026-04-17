import { test } from "node:test";
import { fail } from "node:assert";
import { charCount } from ".";

test("testCharCount", () => {
  const count = charCount("catss");

  let one = 0;
  let two = 0;

  for (const ch of Object.keys(count)) {
    switch (count[ch]) {
      case 1:
        one++;
        break;
      case 2:
        two++;
        break;
      default:
        fail();
    }
  }

  if (one != 3 || two != 1) {
    fail();
  }
});
