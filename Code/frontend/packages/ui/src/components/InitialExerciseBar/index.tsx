import Paice from '@paice/services/client';
import { StudentExerciseDetail } from '@paice/types/exercise';
import { ArrowLeft, Play, Check, FileCode2 } from 'lucide-react';
import { KeyedMutator, SWRResponse } from 'swr';

export default function InitialExerciseBar({ semester_id, course_id, exercise_id, code, graderTaskId, setGraderTaskId, setMode, testCases }: {
	semester_id: number, course_id: string, exercise_id: number, code: string, graderTaskId: string, setGraderTaskId: (graderTaskId: string) => void, setMode: (mode: string) => void, testCases: SWRResponse<StudentExerciseDetail, any, {
		suspense: true;
		fallbackData: StudentExerciseDetail;
		revalidateOnFocus: false;
		revalidateOnReconnect: false;
	}>
}) {
	const onTest = async () => {
		const res = await Paice.studentSendTestRequest(semester_id, course_id, exercise_id, code);
		if (res.ok) {
			const data: { task_id: string } = await res.json();
			setMode("test");
			setGraderTaskId(data.task_id);
			testCases.mutate(testCases.data, { revalidate: true });
			alert("Test request sent successfully");
		}
	}

	const onSubmit = async () => {
		const res = await Paice.studentSendSubmitRequest(semester_id, course_id, exercise_id, code);
		if (res.ok) {
			const data: { task_id: string } = await res.json();
			setMode("submit");
			setGraderTaskId(data.task_id);
			testCases.mutate(testCases.data, { revalidate: true });
			alert("Submission sent successfully");
		}
	}

	return (
		<div className='flex h-12 justify-between my-0 mx-2'>
			<button className="flex flex-row justify-center items-center rounded-full border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 place-content-center px-4 my-2 shadow" onClick={
				() => {
					window.location.href = `/semester/${semester_id}/course/${course_id}`;
				}
			}><ArrowLeft className="mr-1" />Back To Menu</button>
			<div className='flex justify-between gap-4'>
				<button className="flex flex-row justify-center items-center rounded-full border border-gray-400 bg-gray-400/50 hover:bg-gray-500/50 place-content-center px-4 my-2 shadow disabled:bg-gray-500" disabled={graderTaskId !== ""} onClick={onTest}><Play className="mr-1" />Test</button>
				<button className="flex flex-row justify-center items-center rounded-full border border-gray-400 bg-lime-400/50 hover:bg-lime-500/50 place-content-center px-4 my-2 shadow disabled:bg-gray-500" disabled={graderTaskId !== ""} onClick={onSubmit}><Check className="mr-1" />Submit</button>
			</div>
			<button className="flex flex-row justify-center items-center rounded-full border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 place-content-center px-4 my-2 shadow" onClick={
				() => {
					window.location.href = `/semester/${semester_id}/course/${course_id}/exercise/${exercise_id}/result`;
				}
			}><FileCode2 className="mr-1" />Submission Report</button>
		</div>
	)
}