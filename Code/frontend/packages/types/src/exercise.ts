import SubmissionSummary from "./submission";
import TestCase from "./test_case";


export interface InstructorExerciseList {
	exercises: InstructorExerciseSummary[],
	num_pages: number,
}

export interface RecommendedExerciseSummary {
	course_code: string,
	course_id: number,
	difficulty: string,
	exercise_id: number,
	title: string,
	topic: string,
	last_attempted_time: string,
}

export interface InstructorExerciseSummary {
	difficulty: string,
	id: number,
	pass_rate: number,
	question_no: number,
	release_status: string,
	report_count: number,
	title: string,
	topic: string
}

export interface InstructorExerciseDetail {
	id: number,
	description: string,
	difficulty: string,
	exercise_no: number,
	issue_count: number,
	language: string,
	last_update: string,
	pass_rate: number,
	solution?: string,
	stage: string,
	test_cases: TestCase[],
	title: string,
	topic: string,
}

export interface StudentExerciseDetail {
	id: number,
	description: string,
	difficulty: string,
	exercise_no: number,
	issue_count: number,
	issue_reported_by_user: boolean,
	language: string,
	last_update: string,
	solution: string,
	solve_status: string,
	submissions: SubmissionSummary[],
	test_cases: TestCase[],
	title: string,
	topic: string,
}

export interface StudentExerciseList {
	exercises: StudentExerciseSummary[],
	num_pages: number,
}

export interface StudentExerciseSummary {
	id: number,
	difficulty: string,
	question_no: number,
	solve_status: string,
	is_reported: boolean,
	title: string,
	topic: string,
}