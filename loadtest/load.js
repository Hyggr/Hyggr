// Expected busy load: a steady number of people signing up, creating events
// and chatting at the same time. The thresholds are what "still fine" means.
import { sleep } from "k6";
import { perStep, visit } from "./lib.js";

const users = Number(__ENV.USERS || 20);

export const options = {
  stages: [
    { duration: "30s", target: users },
    { duration: "1m", target: users },
    { duration: "15s", target: 0 },
  ],
  thresholds: {
    ...perStep,
    http_req_failed: ["rate<0.01"],
    "http_req_duration{name:POST /api/users}": ["p(95)<2000"],
    "http_req_duration{name:POST /api/events}": ["p(95)<2000"],
    "http_req_duration{name:PUT /send}": ["p(95)<500"],
  },
};

export default function () {
  visit();
  sleep(1);
}
