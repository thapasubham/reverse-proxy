import http from "k6/http";
import { sleep, check } from "k6";
export const options = {
  scenarios: {
    constant_rate: {
      executor: "constant-arrival-rate",
      rate: 200,
      timeUnit: "1s",
      duration: "30s",
      preAllocatedVUs: 300,
      maxVUs: 1000,
    },
  },
};

export default function () {
  const res = http.get("http://localhost:42069");

  check(res, {
    "status is 200": (r) => r.status === 200,
  });
}
