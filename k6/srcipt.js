import http from "k6/http";
import { sleep, check } from "k6";
export const options = {
  scenarios: {
    constant_rate: {
      executor: "constant-arrival-rate",
      rate: 2000,
      timeUnit: "1s",
      duration: "2m",
      preAllocatedVUs: 300,
      maxVUs: 1000,
    },
  },
};

export default function () {
  const res = http.get("http://localhost:8080");

  check(res, {
    "status is 200": (r) => r.status === 200,
  });
}
