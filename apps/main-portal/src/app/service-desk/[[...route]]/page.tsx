"use client";

import { REPORTING_YEAR } from "../../../lib/reporting-defaults";
import FeedbackFollowup from "../../FeedbackFollowup";
import { useSearchParams } from "../../PortalRouting";

export default function ServiceDesk() {
  const query = useSearchParams();
  const initial = {
    year: query.get("year") || REPORTING_YEAR, lab: query.get("lab") || "",
    status: query.get("status") || "", q: query.get("q") || "", p: query.get("p") || "",
    feedback: query.get("feedback") || "", explore: query.get("explore") || "",
  };
  return <FeedbackFollowup key={JSON.stringify(initial)} scope="mrb" initial={initial} />;
}
