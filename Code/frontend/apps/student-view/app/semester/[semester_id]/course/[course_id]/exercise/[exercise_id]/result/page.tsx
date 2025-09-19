"use client";

import Paice from "@paice/services/client";
import { useParams } from "next/navigation";
import useSWR from "swr";
import React from 'react'


export default function Page() {
	const params = useParams();

	const semester_id = parseInt(params.semester_id as string);
	const course_id = params.course_id as string;
	const exercise_id = parseInt(params.exercise_id as string);

	const last_submission_id = useSWR(
		["Student last submission id", semester_id, course_id, exercise_id],
		([key, semester_id, course_id, exercise_id]: [key: string, semester_id: number, course_id: string, exercise_id: number]) =>
			Paice.getStudentLastSubmissionId(semester_id, course_id, exercise_id),
		{
			suspense: true,
			fallbackData: null,
		}
	)

	if (!last_submission_id.isLoading) {
		if (last_submission_id.data) {
			const submission_id = last_submission_id.data;
			window.location.href = `/semester/${semester_id}/course/${course_id}/exercise/${exercise_id}/result/${submission_id}`;
		}
		else {
			window.location.href = `/semester/${semester_id}/course/${course_id}/exercise/${exercise_id}/result/0`;
		}
	}
	return (<div>Loading...</div>)

}