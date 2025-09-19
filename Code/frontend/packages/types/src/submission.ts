import TestCase from "./test_case";

export default interface SubmissionSummary {
	submission_id: number,
	submission_status: string,
	submission_time: string,
}

export interface SubmissionDetail {
	code: string,
	results: ExecutionResultSummary[],
	solve_status: string,
	submit_time: string,
}

export interface ExecutionResultSummary extends TestCase {
	actual_output: string,
	verdict: string,
	error_message: string,
}