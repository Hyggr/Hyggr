// The Go server alone, on routes that do no work behind them: the most
// requests it can answer, to compare the real flows against.
import http from "k6/http";
import { check } from "k6";
import { API } from "./lib.js";

export const options = {
  stages: [
    { duration: "20s", target: 100 },
    { duration: "40s", target: 100 },
    { duration: "10s", target: 0 },
  ],
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<100"],
  },
};

export default function () {
  check(http.get(`${API}/api/health`, { tags: { name: "GET /api/health" } }), {
    "health 200": (r) => r.status === 200,
  });
  check(http.get(`${API}/api/config`, { tags: { name: "GET /api/config" } }), {
    "config 200": (r) => r.status === 200,
  });
}
