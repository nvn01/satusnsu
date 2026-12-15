"use client";

import dynamic from "next/dynamic";
import PageSkeleton from "./PageSkeleton";

// Keep these imports explicit so Next can split each feature at build time.
// The access boundary mounts only the workspace selected by the current route.
export const RecordTable = dynamic(() => import("./RecordTable"), { loading: PageSkeleton });
export const SpartaActivities = dynamic(() => import("./SpartaActivities"), { loading: PageSkeleton });
export const ValidatedActivities = dynamic(() => import("./ValidatedActivities"), { loading: PageSkeleton });
export const ManualUpWorkspace = dynamic(() => import("./ManualUpWorkspace"), { loading: PageSkeleton });
export const AkipWorkspace = dynamic(() => import("./AkipWorkspace"), { loading: PageSkeleton });
export const AdminDataWorkspace = dynamic(() => import("./AdminDataWorkspace"), { loading: PageSkeleton });
export const CooperationWorkspace = dynamic(() => import("./CooperationWorkspace"), { loading: PageSkeleton });
export const FeedbackFollowup = dynamic(() => import("./FeedbackFollowup"), { loading: PageSkeleton });
export const SistuOverview = dynamic(() => import("./SistuOverview"), { loading: PageSkeleton });
export const ExecutiveDashboard = dynamic(() => import("./ExecutiveDashboard"), { loading: PageSkeleton });
export const MrbDashboard = dynamic(() => import("./MrbDashboard"), { loading: PageSkeleton });
export const ReportLibrary = dynamic(() => import("./ReportLibrary"), { loading: PageSkeleton });
export const SistuWorkspace = dynamic(() => import("./SistuWorkspace"), { loading: PageSkeleton });
export const SistuInsights = dynamic(() => import("./SistuInsights"), { loading: PageSkeleton });
export const SistuCmcRedirect = dynamic(() => import("./SistuCmcRedirect"), { loading: PageSkeleton });
export const AnalysisDetail = dynamic(() => import("./AnalysisDetail"), { loading: PageSkeleton });
export const AnalysisOverview = dynamic(() => import("./AnalysisOverview"), { loading: PageSkeleton });
export const RequestOutcomes = dynamic(() => import("./RequestOutcomes"), { loading: PageSkeleton });
export const DirectorCmcPage = dynamic(() => import("./DirectorCmcPage"), { loading: PageSkeleton });
export const CooperationInsights = dynamic(() => import("./CooperationInsights"), { loading: PageSkeleton });
export const CustomerCmcCoverage = dynamic(() => import("./CustomerCmcCoverage"), { loading: PageSkeleton });
export const RecalibrationCalendar = dynamic(() => import("./RecalibrationCalendar"), { loading: PageSkeleton });
