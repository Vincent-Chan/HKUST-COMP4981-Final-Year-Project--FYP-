import Paice from '@paice/services/client';
import { InstructorExerciseDetail } from '@paice/types/exercise';
import { ArrowLeft, Trash2, BookMarked, Save, CircleX, Ban } from 'lucide-react';
import { KeyedMutator } from 'swr';


export default function InstructorDraftExerciseBar({ semester_id, course_id, exercise_id, stage, exercise, mutate }: { semester_id: number, course_id: string, exercise_id: number, stage: string, exercise: InstructorExerciseDetail, mutate: KeyedMutator<InstructorExerciseDetail> }) {
	const deleteExercise = async () => {
		if (confirm("Are you sure you want to delete this exercise?\nThis action cannot be undone.")) {
			const res = await Paice.instructorDeleteExercise(semester_id, course_id, exercise_id);
			if (res.ok) {
				alert("Exercise deleted successfully");
				window.location.href = `/semester/${semester_id}/course/${course_id}`;
			}
			else {
				alert("Error deleting exercise, status code: " + res.status);
			}
		}
	}

	const generate = async () => {
		if (confirm("Are you sure you want to submit this exercise for next stage generation?\nAny changes made to the exercise will be saved.")) {
			const saved = await onSave(false);
			if (!saved) {
				return;
			}
			const res = await Paice.instructorGenerateRound2(semester_id, course_id, exercise_id)
			if (res.ok) {
				alert("Successfully submitted for next stage generation")
				window.location.href = `/semester/${semester_id}/course/${course_id}`;
			} else {
				alert("Error submitting for next stage, status code: " + res.status);
			}
		}
	}

	const publish = async () => {
		if (confirm("Are you sure you want to publish this exercise?\nAny changes made to the exercise will be saved.")) {
			const res = await Paice.instructorPublishExercise(semester_id, course_id, exercise_id, exercise);
			if (res.ok) {
				alert("Successfully published exercise");
				window.location.href = `/semester/${semester_id}/course/${course_id}`;
			} else {
				alert("Error publishing exercise, status code: " + res.status);
			}
		}
	}

	const unpublish = async () => {
		if (confirm("Are you sure you want to unpublish this exercise?\nAny changes made to the exercise will be saved.")) {
			const res = await Paice.instructorUnpublishExercise(semester_id, course_id, exercise_id, exercise);
			if (res.ok) {
				alert("Successfully changed exercise to unpublished");
				window.location.href = `/semester/${semester_id}/course/${course_id}`;
			} else {
				alert("Error unpublishing exercise, status code: " + res.status);
			}
		}
	}

	const onSave = async (verbose: boolean) => {
		const res = await Paice.instructorUpdateExercise(semester_id, course_id, exercise_id, exercise);
		if (res.ok) {
			if (verbose)
				alert("Successfully saved exercise");
			return true;
		} else {
			alert("Error saving exercise, status code: " + res.status);
			return false;
		}
	}

	const onCancel = () => {
		if (confirm("Are you sure you want to discard all changes?\nThis action cannot be undone.")) {
			mutate(exercise, { revalidate: true });
		}
	}

	return (
		<div className='flex h-12 justify-between my-0 mx-2'>
			<div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 place-content-center px-4 my-2 flex items-center" onClick={
				() => {
					window.location.href = `/semester/${semester_id}/course/${course_id}`;
				}
			}><ArrowLeft className="mr-2" />Back</button></div>

			<div className='flex justify-between gap-4'>
				<div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-red-200 hover:bg-red-300 place-content-center px-4 my-2 flex items-center" onClick={deleteExercise}><Trash2 className="mr-2" />Delete</button></div>
				{stage == "draft_round1" && <div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-lime-400/50 hover:bg-lime-500/50 place-content-center px-4 my-2 flex items-center" onClick={generate}><BookMarked className="mr-2" />Next Stage</button></div>}
				{(stage == "draft_round2") && <div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-lime-400/50 hover:bg-lime-500/50 place-content-center px-4 my-2 flex items-center" onClick={unpublish}><BookMarked className="mr-2" />Next Stage</button></div>}
				{(stage == "unpublished") && <div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-lime-400/50 hover:bg-lime-500/50 place-content-center px-4 my-2 flex items-center" onClick={publish}><BookMarked className="mr-2" />Publish</button></div>}
				{(stage == "published") && <div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-rose-400/50 hover:bg-rose-500/50 place-content-center px-4 my-2 flex items-center" onClick={unpublish}><Ban className="mr-2" />Unpublish</button></div>}
			</div>

			<div className='flex justify-between gap-4'>
				<div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-gray-300 hover:bg-gray-400 place-content-center px-4 my-2 flex items-center" onClick={() => onCancel()}><CircleX className="mr-2" />Cancel</button></div>
				<div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-green-300 hover:bg-green-400 place-content-center px-4 my-2 flex items-center" onClick={() => onSave(true)}><Save className="mr-2" />Save</button></div>
			</div>
		</div>
	)
}