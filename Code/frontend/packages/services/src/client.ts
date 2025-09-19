import Healthz from "@paice/types/healthz"
import { InstructorExerciseDetail, StudentExerciseDetail, StudentExerciseList } from "@paice/types/exercise"
import SubmissionSummary, { SubmissionDetail } from "@paice/types/submission"

import { CourseInfoStudent, CourseSummary, CourseSummaryInstructor } from "@paice/types/course"
import { RecommendedExerciseSummary } from "@paice/types/exercise"

import { StudentStatisticsSummary } from "@paice/types/statistics"
import { ReportIssues } from "@paice/types/report_issues"

import { CourseInfoInstructor } from "@paice/types/course"
import { WeekScheduleSummaryInstructor, WeekScheduleSummaryStudent, WeekScheduleUpdate } from "@paice/types/week_schedule"
import { WeekTopicSummaryInstructor, WeekTopicSummaryStudent } from "@paice/types/topic"

import { InstructorExerciseList, InstructorExerciseSummary } from "@paice/types/exercise"

import { StudentList } from "@paice/types/student_list"
import { UserInfoSummary, StudentInfoSummary, BasicInfo } from "@paice/types/user_info"

import { GenerationRequest, GenerationRequestRound1 } from "@paice/types/generation_request"
import { diffieHellman } from "crypto"
import { title } from "process"
import TestCase from "@paice/types/test_case"
import { IssuePage } from "@paice/types/issue"

export default class Paice {
	private static readonly backend = 'http://localhost:3080'

	private static async GET(url: string, params: any = {}) {
		const queryString = new URLSearchParams(params).toString();
		if (queryString) {
			url += `?${queryString}`;
		}
		const res = await fetch(`${url}`, {
			method: 'GET',
			headers: {
				"Cache-Control": "no-cache",
			},
			credentials: 'include',
			mode: 'cors',
		})
		return res
	}
	private static async GET_JSON(url: string, params: any = {}) {
		const res = await Paice.GET(url, params)
		const json = await res.json()
		return json
	}

	private static async POST(url: string, body: any = {}, params: any = {}) {
		const queryString = new URLSearchParams(params).toString();
		if (queryString) {
			url += `?${queryString}`;
		}
		const res = await fetch(`${url}`, {
			method: 'POST',
			headers: {
				'Content-Type': 'application/json',
			},
			body: JSON.stringify(body),
			credentials: 'include',
			mode: 'cors',
		});
		if (!res.ok) {
			throw new Error(`HTTP error! status: ${res.status}`);
		}
		return res;
	}

	private static async DELETE(url: string, params: any = {}) {
		const queryString = new URLSearchParams(params).toString();
		if (queryString) {
			url += `?${queryString}`;
		}
		const res = await fetch(`${url}`, {
			method: 'DELETE',
			credentials: 'include',
			mode: 'cors',
		});
		if (!res.ok) {
			throw new Error(`HTTP error! status: ${res.status}`);
		}
		return res;
	}

	public static async getHealthz(): Promise<Healthz> {
		const res = await Paice.GET_JSON(`${Paice.backend}/healthz`)
		return res
	}

	public static async getStudentBasicInfo(semester: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student`, { semester })
		const info: BasicInfo = res.data;
		return info;
	}

	public static getDummyBasicInfo(semester: number = 2430): BasicInfo {
		const info: BasicInfo = {
			courses: [
				{
					course_code: 'Loading...',
					id: 0,
					name: 'Loading...',
				}
			],
			user: {
				email: 'Loading...',
				name: 'Loading...',
			}
		}

		return info;
	}

	// For instructor course menu page (view & edit) ----- START -----

	// correspond to Task 135
	public static async getCourseInfoInstructor(course_id: string, semester: number) {

		// const res = await Paice.GET(`${Paice.backend}/v1/instructor/courses/${course_id}`, {semester: semester})
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/instructor/courses/${course_id}`, { semester })

		const info: CourseInfoInstructor = res.data;

		return info;
	}

	public static getDummyCourseInfoInstructor(course_id: string = '0', semester: number = 2430): CourseInfoInstructor {
		const info: CourseInfoInstructor = {
			schedules: [
				{
					topics: [
					],
					week_no: 0,
				},
			],
			summary: {
				course_code: 'Loading...',
				id: 0,
				name: 'Loading...',
			}
		}

		return info;
	}

	// correspond to Task 127
	public static getExerciseListInstructor(course_id: string, page: number, stage: string, callback: (data: InstructorExerciseList) => void) {
		const queryString = new URLSearchParams({ page: page.toString(), stage }).toString();
		let url = `${Paice.backend}/v1/instructor/courses/${course_id}/exercises`;
		if (queryString) {
			url += `?${queryString}`;
		}
		const eventSource = new EventSource(url, { withCredentials: true });

		eventSource.onmessage = (event) => {
			const data: InstructorExerciseList = JSON.parse(event.data);
			callback(data); // Pass the data to the callback function
		};

		eventSource.onerror = () => {
			eventSource.close(); // Close the connection on error
		};

		return () => {
			eventSource.close(); // Cleanup function to close the connection
		};
	}

	public static getDummyExerciseListInstructor(user_id: number = 0, course_id: string = '0', page: number = 0, stage: string = 'all'): InstructorExerciseList {
		const exerciseList: InstructorExerciseList = {
			exercises: [
				{
					difficulty: 'Easy',
					id: 0,
					pass_rate: 0.0,
					question_no: 0,
					release_status: 'Failed',
					report_count: 0,
					title: 'Loading...',
					topic: 'Loading...',
				},
			],
			num_pages: 0,
		}
		return exerciseList;
	}

	// correspond to Task 156
	public static async getStudentList(course_id: string, page: number) {

		const res = await Paice.GET_JSON(`${Paice.backend}/v1/instructor/courses/${course_id}/student`, { page })
		// const res = await Paice.GET(`${Paice.backend}/v1/instructor/courses/1/student`, { page: 1 })

		const studentList: StudentList = {
			students: res.data.students,
			num_pages: res.data.num_pages,
		}

		return studentList;
	}
	public static getDummyStudentList(user_id: number = 0, course_id: string = '0', page: number = 0): StudentList {
		const studentList: StudentList = {
			students: [
				{
					email: 'Loading...',
					id: 0,
					major: ['Loading...'],
					name: 'Loading...',
				}
			],
			num_pages: 0,
		}

		return studentList;
	}
	// For instructor course menu page (view & edit) ----- END -----

	public static async getStudentCourseList(semester: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student/courses`, { semester });
		const courses: CourseSummary[] = res.data.courses;
		return courses;
	}

	public static getDummyStudentCourseList(semester: number = 2430): CourseSummary[] {
		const courses: CourseSummary[] = [
			{
				course_code: 'Loading...',
				id: 0,
				name: 'Loading...',
			}
		]
		return courses;
	}

	public static async getStudentRecommendedExercise(semester: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student/recommended_exercises`, { semester: semester })
		const recommendedExercise: RecommendedExerciseSummary[] = res.data.exercises
		return recommendedExercise;
	}
	public static getDummyStudentRecommendedExercise(semester: number = 0): RecommendedExerciseSummary[] {
		const recommendedExercise: RecommendedExerciseSummary[] = [
			{
				course_code: 'Loading...',
				course_id: 0,
				difficulty: 'Easy',
				exercise_id: 0,
				title: 'Loading...',
				topic: 'Loading...',
				last_attempted_time: 'Loading...'
			},
		]

		return recommendedExercise;
	}

	public static async getStudentStatistics(semester: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student/stat`, { semester: semester })
		const statistics: StudentStatisticsSummary = res.data;
		return statistics;
	}

	public static getDummyStudentStatistics(semester: number = 0): StudentStatisticsSummary {
		const statistics: StudentStatisticsSummary = {
			today_solve_count: 0,
			total_solve_count: 0,
		}
		return statistics;
	}

	public static async getInstructorCourseList(semester: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/instructor/courses`, { semester })
		const courseList: CourseSummaryInstructor[] = res.data.courses;
		return courseList;
	}

	public static getDummyInstructorCourseList(semester: number = 2430): CourseSummaryInstructor[] {
		const courseList: CourseSummaryInstructor[] = [
			{
				course_code: 'Loading...',
				id: 0,
				name: 'Loading...',
				statistics: {
					issue_count: 0,
					review_exercise_count: 0,
					unpublished_exercise_count: 0,
				},
			},
		]

		return courseList;
	}

	public static async getInstructorBasicInfo(semester: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/instructor`, { semester })
		const info: BasicInfo = res.data;
		return info
	}

	public static async getInstructorExercise(semester: number, course_id: string, exercise_id: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/instructor/courses/${course_id}/exercises/${exercise_id}`, { semester })
		const exercise: InstructorExerciseDetail = res.data;
		return exercise
	}

	public static getDummyInstructorExercise(semester: number = 0, course_id: string = "", exercise_id: number = 0) {
		const exercise: InstructorExerciseDetail = {
			id: exercise_id,
			difficulty: 'Loading...',
			title: 'Loading...',
			topic: 'Loading...',
			description: 'Loading...',
			solution: 'Loading...',
			exercise_no: 0,
			issue_count: 0,
			language: 'Loading...',
			last_update: 'Loading...',
			pass_rate: 0.0,
			stage: "unpublished",
			test_cases: [
				{
					id: 0,
					input: 'Loading...',
					output: 'Loading...',
					visibility: "visible",
					verdict: 'Loading...',
				},
			],
		}
		return exercise
	}

	public static async getStudentExercise(semester: number, course_id: string, exercise_id: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student/courses/${course_id}/exercises/${exercise_id}`, { semester })
		const exercise: StudentExerciseDetail = res.data;
		return exercise
	}

	public static getDummyStudentExercise(semester: number = 0, course_id: string = "", exercise_id: number = 0) {
		const exercise: StudentExerciseDetail = {
			id: exercise_id,
			difficulty: 'Loading...',
			title: 'Loading...',
			topic: 'Loading...',
			description: 'Loading...',
			solution: 'Loading...',
			exercise_no: 0,
			issue_count: 0,
			language: 'Loading...',
			last_update: 'Loading...',
			solve_status: 'unattempted',
			issue_reported_by_user: false,
			submissions: [],
			test_cases: [
				{
					id: 0,
					input: 'Loading...',
					output: 'Loading...',
					visibility: "visible",
					verdict: 'Loading...',
				},
			],
		}
		return exercise
	}

	public static async getStudentSubmission(semester: number, course_id: string, exercise_id: number, submission_id: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student/courses/${course_id}/exercises/${exercise_id}/submissions/${submission_id}`, { semester })
		const submission: SubmissionDetail = res.data;
		return submission
	}

	public static getDummyStudentSubmission(semester: number = 0, course_id: string = "", exercise_id: number = 0, submission_id: number = 0) {
		const submission: SubmissionDetail = {
			code: 'Loading...',
			results: [],
			solve_status: 'Loading...',
			submit_time: 'Loading...',
		}
		return submission
	}

	public static async getStudentCourseInfo(semester: number, course_id: string) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student/courses/${course_id}`, { semester })
		const info: CourseInfoStudent = res.data
		return info
	}

	public static getDummyStudentCourseInfo(semester: number = 0, course_id: string = "0") {
		const info: CourseInfoStudent = {
			schedules: [],
			summary: {
				course_code: 'Loading...',
				id: 0,
				name: 'Loading...',
			}
		}
		return info
	}

	public static async getStudentExerciseList(semester: number, course_id: string, topics: WeekTopicSummaryStudent[], page: number) {
		// Add delay of 10s for debugging
		if (topics.length === 0) {
			return this.getDummyStudentExerciseList();
		}
		const topicIds = topics.map((topic) => topic.id);

		const params = {
			semester: semester.toString(),
			page: page.toString(),
			topics: topicIds.join(","),
		};
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student/courses/${course_id}/exercises`, params)
		const exerciseList: StudentExerciseList = res.data
		return exerciseList
	}

	public static getDummyStudentExerciseList(semester: number = 0, course_id: string = "0", topics: WeekTopicSummaryStudent[] = [], page: number = 0): StudentExerciseList {
		const exerciseList: StudentExerciseList = {
			exercises: [
			],
			num_pages: 0,
		}
		return exerciseList
	}

	public static async getStudentLastSubmissionId(semester: number, course_id: string, exercise_id: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student/courses/${course_id}/exercises/${exercise_id}/last_submission`, { semester })
		const id: number | undefined | null = res.data?.id
		return id
	}

	public static async getStudentSubmissionDetails(semester: number, course_id: string, exercise_id: number, submission_id: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/student/courses/${course_id}/exercises/${exercise_id}/submissions/${submission_id}`, { semester })
		const submission: SubmissionDetail = res.data
		return submission
	}

	public static async getStudentExerciseResult(semester: number, course_id: string, exercise_id: number) {
		const submission_id = await Paice.getStudentLastSubmissionId(semester, course_id, exercise_id)
		if (submission_id === undefined || submission_id === null) {
			return null
		}
		return await Paice.getStudentSubmissionDetails(semester, course_id, exercise_id, submission_id)
	}

	public static getDummyStudentExerciseResult(semester: number = 0, course_id: string = "0", exercise_id: number = 0, submission_id: number = 0) {
		return null
	}

	public static async getStudentStyleSuggestion(semester: number, course_id: string, exercise_id: number, submission_id: number): Promise<string | null> {
		const fetchStyleSuggestion = async (): Promise<string | null> => {
			const res = await Paice.GET(`${Paice.backend}/v1/student/courses/${course_id}/exercises/${exercise_id}/submissions/${submission_id}/style`, { semester });

			if (res.status === 200) {
				const data = await res.json();
				return data.data.style; // Return the style suggestion if available
			} else if (res.status === 204) {
				return null; // No content, continue polling
			} else {
				throw new Error(`Failed to fetch style suggestion: ${res.status}`);
			}
		};

		return new Promise((resolve, reject) => {
			const poll = async () => {
				try {
					const style = await fetchStyleSuggestion();
					if (style !== null) {
						resolve(style); // Resolve the promise when the style suggestion is available
					} else {
						setTimeout(poll, 3000); // Retry after 3 seconds
					}
				} catch (error) {
					reject(error); // Reject the promise if an error occurs
				}
			};

			poll(); // Start polling
		});
	}

	public static getDummyStudentStyleSuggestion(semester: number = 0, course_id: string = "", exercise_id: number = 0): string | null {
		return "Loading..."
	}

	public static async studentReportIssue(semester: number, course_id: string, exercise_id: number, issue: ReportIssues) {
		const res = await Paice.POST(`${Paice.backend}/v1/student/courses/${course_id}/exercises/${exercise_id}/issue`, { issue }, { semester })
		return res
	}

	public static loginUrl(callback?: string) {
		const url = new URL(`${Paice.backend}/v1/auth/login`);
		if (callback) {
			url.searchParams.append('callback', callback);
		}
		return url.toString();
	}

	public static async instructorUpdateTopic(semester: number, course_id: string, topics: WeekScheduleSummaryInstructor[], deletedTopics: WeekScheduleSummaryInstructor[]) {
		const res = await Paice.POST(`${Paice.backend}/v1/instructor/courses/${course_id}`, {
			delete: deletedTopics.map((topic) => {
				return {
					id: topic.topics[0]!.id,
					name: topic.topics[0]!.name,
				}
			}),
			new: topics.map((topic) => {
				return {
					topics: topic.topics.map((t) => {
						return {
							id: t.id,
							name: t.name,
						}
					}),
					week_no: topic.week_no,
				}
			}),
		},
			{ semester })
		return res
	}

	public static async instructorGenerateRound1(semester: number, course_id: string, requests: GenerationRequestRound1[]) {
		const res = await Paice.POST(`${Paice.backend}/v1/instructor/courses/${course_id}/generate/round1`, { requests }, { semester })
		return res
	}

	public static async instructorGenerateRound2(semester: number, course_id: string, exercise_id: number) {
		const res = await Paice.POST(`${Paice.backend}/v1/instructor/courses/${course_id}/generate/round2`, { id: exercise_id }, { semester })
		return res
	}

	public static async instructorDeleteExercise(semester: number, course_id: string, exercise_id: number) {
		const res = await Paice.DELETE(`${Paice.backend}/v1/instructor/courses/${course_id}/exercises/${exercise_id}`, { semester })
		return res
	}

	public static async instructorUpdateExercise(semester: number, course_id: string, exercise_id: number, exercise: InstructorExerciseDetail) {
		const res = await Paice.POST(`${Paice.backend}/v1/instructor/courses/${course_id}/exercises/${exercise_id}`, {
			exercise: {
				description: exercise.description,
				difficulty: exercise.difficulty,
				solution: exercise.solution || "",
				status: exercise.stage,
				test_cases: exercise.test_cases.map((test_case) => {
					return {
						id: test_case.id,
						input: test_case.input,
						output: test_case.output,
						visibility: test_case.visibility,
					}
				}),
				title: exercise.title,
			}
		}, { semester })
		return res
	}

	public static async instructorPublishExercise(semester: number, course_id: string, exercise_id: number, exercise: InstructorExerciseDetail) {
		return this.instructorUpdateExercise(semester, course_id, exercise_id, {
			...exercise,
			stage: "published",
		})
	}

	public static async instructorUnpublishExercise(semester: number, course_id: string, exercise_id: number, exercise: InstructorExerciseDetail) {
		return this.instructorUpdateExercise(semester, course_id, exercise_id, {
			...exercise,
			stage: "unpublished",
		})
	}

	public static async studentSendTestRequest(semester: number, course_id: string, exercise_id: number, code: string) {
		const res = await Paice.POST(`${Paice.backend}/v1/student/courses/${course_id}/exercises/${exercise_id}/test`, { code }, { semester })
		return res
	}

	public static async studentSendSubmitRequest(semester: number, course_id: string, exercise_id: number, code: string) {
		const res = await Paice.POST(`${Paice.backend}/v1/student/courses/${course_id}/exercises/${exercise_id}/submit`, { code }, { semester })
		return res
	}

	public static async studentGetGradingResult(semester: number, course_id: string, exercise_id: number, task_id: string): Promise<TestCase[] | null> {
		const fetchGradingResult = async (): Promise<TestCase[] | null> => {
			const res = await Paice.GET(`${Paice.backend}/v1/student/courses/${course_id}/exercises/${exercise_id}/grade_result`, { semester, task_id });
			if (res.status === 200) {
				const data: { data: TestCase[] } = await res.json();
				return data.data;
			} else if (res.status === 204) {
				return null; // No content, continue polling
			} else {
				throw new Error(`Failed to fetch grading report: ${res.status}`);
			}
		};

		return new Promise((resolve, reject) => {
			const poll = async () => {
				try {
					const report = await fetchGradingResult();
					if (report !== null) {
						resolve(report); // Resolve the promise when the style suggestion is available
					} else {
						setTimeout(poll, 3000); // Retry after 3 seconds
					}
				} catch (error) {
					reject(error); // Reject the promise if an error occurs
				}
			};

			poll(); // Start polling
		});
	}

	public static async instructorGetIssueList(semester: number, course_id: string, exercise_id: number, page: number) {
		const res = await Paice.GET_JSON(`${Paice.backend}/v1/instructor/courses/${course_id}/exercises/${exercise_id}/issues`, { semester, page })
		const issueList: IssuePage = res.data
		return issueList
	}

	public static getDummyInstructorIssueList(semester: number = 0, course_id: string = "0", exercise_id: number = 0, page: number = 0): IssuePage {
		const issueList: IssuePage = {
			issues: [],
			num_pages: 0,
		}
		return issueList
	}

	public static async instructorResolveIssue(semester: number, course_id: string, exercise_id: number, issue_id: number) {
		const res = await Paice.DELETE(`${Paice.backend}/v1/instructor/courses/${course_id}/exercises/${exercise_id}/issues/${issue_id}`, { semester })
		return res
	}
}