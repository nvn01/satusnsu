"use client";

import dynamic from "next/dynamic";
import Loading from "./loading";

// Keep these imports explicit so Next can split each feature at build time.
// The access boundary mounts only the workspace selected by the current route.
export const ManualUpWorkspace = dynamic(() => import("./ManualUpWorkspace"), { loading: Loading });
export const AkipWorkspace = dynamic(() => import("./AkipWorkspace"), { loading: Loading });
export const AdminDataWorkspace = dynamic(() => import("./AdminDataWorkspace"), { loading: Loading });
export const CooperationWorkspace = dynamic(() => import("./CooperationWorkspace"), { loading: Loading });
export const FeedbackFollowup = dynamic(() => import("./FeedbackFollowup"), { loading: Loading });
export const SistuOverview = dynamic(() => import("./SistuOverview"), { loading: Loading });
export const ExecutiveDashboard = dynamic(() => import("./ExecutiveDashboard"), { loading: Loading });
export const MrbDashboard = dynamic(() => import("./MrbDashboard"), { loading: Loading });
export const ReportLibrary = dynamic(() => import("./ReportLibrary"), { loading: Loading });
export const SistuWorkspace = dynamic(() => import("./SistuWorkspace"), { loading: Loading });
export const SistuInsights = dynamic(() => import("./SistuInsights"), { loading: Loading });
export const SistuCmcRedirect = dynamic(() => import("./SistuCmcRedirect"), { loading: Loading });
export const AnalysisDetail = dynamic(() => import("./AnalysisDetail"), { loading: Loading });
export const AnalysisOverview = dynamic(() => import("./AnalysisOverview"), { loading: Loading });
export const RequestOutcomes = dynamic(() => import("./RequestOutcomes"), { loading: Loading });
export const DirectorCmcPage = dynamic(() => import("./DirectorCmcPage"), { loading: Loading });
export const CooperationInsights = dynamic(() => import("./CooperationInsights"), { loading: Loading });
export const CustomerCmcCoverage = dynamic(() => import("./CustomerCmcCoverage"), { loading: Loading });
export const RecalibrationCalendar = dynamic(() => import("./RecalibrationCalendar"), { loading: Loading });
