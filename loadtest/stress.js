// Raises the load in steps, well past the expected load, to find where Hyggr
// starts failing or slowing down and which part gives first. The thresholds
// don't stop the run: the point is to see the whole curve.
import { perStep, visit } from "./lib.js";

const max = Number(__ENV.USERS || 200);

export const options = {
  stages: [
    { duration: "30s", target: max / 8 },
    { duration: "30s", target: max / 4 },
    { duration: "30s", target: max / 2 },
    { duration: "30s", target: max },
    { duration: "30s", target: max },
    { duration: "20s", target: 0 },
  ],
  thresholds: {
    ...perStep,
    http_req_failed: ["rate<0.05"],
    http_req_duration: ["p(95)<3000"],
  },
};

export default function () {
  visit();
}
