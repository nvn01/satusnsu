"use client";

import dynamic from "next/dynamic";
import PageSkeleton from "./PageSkeleton";

// Detail tools sit below dashboard features so cards never import their own registry.
export const RecordTable = dynamic(() => import("./RecordTable"), { loading: PageSkeleton });
export const SpartaActivities = dynamic(() => import("./SpartaActivities"), { loading: PageSkeleton });
export const ValidatedActivities = dynamic(() => import("./ValidatedActivities"), { loading: PageSkeleton });
