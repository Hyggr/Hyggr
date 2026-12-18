// One visitor, a few times: checks that the setup works before loading it.
import { perStep, visit } from "./lib.js";

export const options = {
  vus: 1,
  iterations: 3,
  thresholds: {
    ...perStep,
    checks: ["rate==1"],
  },
};

export default function () {
  visit();
}
