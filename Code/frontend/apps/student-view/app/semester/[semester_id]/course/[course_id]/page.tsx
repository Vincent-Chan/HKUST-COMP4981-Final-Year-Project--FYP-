"use client";

import Paice from "@paice/services/client";
import { StudentExerciseSummary } from "@paice/types/exercise";
import { WeekTopicSummaryStudent } from "@paice/types/topic";
import { CheckSquare, ChevronLeft, ChevronRight, CircleCheckBig, CircleDashed, Square, XSquare } from "lucide-react";
import { useParams } from "next/navigation";
import { useState } from "react";
import useSWR from "swr";

export default function Page() {
	const params = useParams();
	const semester_id = parseInt(params.semester_id as string);
	const course_id = params.course_id as string;
	const [page, setPage] = useState(1);

	const [needFetch, setNeedFetch] = useState(true);
	const [topics, setTopics] = useState<WeekTopicSummaryStudent[]>([]);

	const weeks = useSWR(
		["Student week schedule", semester_id, course_id],
		needFetch ? ([key, semester_id, course_id]: [key: string, semester_id: number, course_id: string]) => Paice.getStudentCourseInfo(semester_id, course_id) : null,
		{
			suspense: true,
			fallbackData: Paice.getDummyStudentCourseInfo(),
		}
	)
	const selectAll = () => {
		const allTopics = weeks.data.schedules.map((week) => week.topics).flat();
		setTopics(allTopics);
		setPage(1);
	}
	const unselectAll = () => {
		setTopics([]);
		setPage(1);
	}

	if (needFetch && !weeks.isLoading) {
		setNeedFetch(false);
		selectAll();
	}

	const getDifficultyStyle = (difficulty: string) => {
		switch (difficulty) {
			case 'Easy':
				return "flex flex-grow text-center justify-center items-center rounded-md bg-lime-600 text-white px-2 overflow-hidden text-ellipsis line-clamp-1";
				break;

			case 'Medium':
				return "flex flex-grow text-center justify-center items-center rounded-md bg-amber-500 text-white px-2 overflow-hidden text-ellipsis line-clamp-1";
				break;

			case 'Hard':
				return "flex flex-grow text-center justify-center items-center rounded-md bg-red-600 text-white px-2 overflow-hidden text-ellipsis line-clamp-1";
				break;

			default:
				return "flex flex-grow text-center justify-center items-center rounded-md bg-lime-600 text-white px-2 overflow-hidden text-ellipsis line-clamp-1";
				break;
		}
	}

	const exercises = useSWR(
		["Student exercise list", semester_id, course_id, topics, page],
		([key, semester_id, course_id, topics, page]: [key: string, semester_id: number, course_id: string, topics: WeekTopicSummaryStudent[], page: number]) => Paice.getStudentExerciseList(semester_id, course_id, topics, page),
		{
			suspense: true,
			fallbackData: Paice.getDummyStudentExerciseList(),
		}
	)

	return (
		<div className="flex w-full min-h-0">
			<div className="w-1/3 flex flex-col min-h-0">
				<div className="justify-start items-start my-1">
					<button className="flex flex-row mx-2 text-base items-center text-black hover:text-gray-400" onClick={() => {
						window.location.href = `/semester/${semester_id}`;
					}}><ChevronLeft className="color-black" />Back to main menu</button>
				</div>
				<div className="flex flex-col justify-center items-center text-gray-500 my-2">
					{weeks.isLoading ? "Loading..." : "Please select one or more topics"}
				</div>
				{!weeks.isLoading && <>
					<div className="flex flex-row justify-end items-center my-2">
						<button className="flex flex-row text-blue-400 py-1 rounded-full shadow border-2 border-blue-400 bg-white hover:bg-gray-100 place-content-center px-4 my-1 items-center" onClick={() => {
							selectAll();
						}}>
							<CheckSquare className="mr-2" />
							Select all
						</button>
						<button className="flex flex-row text-black py-1 mx-2 rounded-full shadow border-2 border-white bg-gray-200 hover:bg-gray-300 place-content-center px-4 my-1 items-center" onClick={() => {
							unselectAll();
						}}>
							<XSquare className="mr-2" />
							Unselect all
						</button>
						<div className="w-1/12"></div>
					</div>
					<div className="flex flex-col min-h-0 grow overflow-y-auto">
						{
							weeks.data.schedules.map((week) => (
								<div key={week.week_no} className="flex flex-col justify-center items-center w-full">
									<div className="flex flex-row text-gray-500 w-5/6 my-1">
										<div className="flex text-center justify-center items-center text-black px-2">
											Week {week.week_no}
										</div>
										<div className="flex flex-col grow">
											{week.topics.length === 0 &&
												<div className="flex text-center justify-center items-center text-gray-500 px-2">
													No topics available
												</div>
											}
											{week.topics.length > 0 && week.topics.map((topic => (
												<button className={
													topics.find((t) => t.id === topic.id) ?
														"text-center justify-center items-center rounded-md bg-white hover:bg-blue-50 border-blue-400 py-1 border-2 text-blue-400 px-2 my-1 overflow-hidden text-wrap line-clamp-1 transition-all duration-150 ease-linear" :
														"text-center justify-center items-center rounded-md bg-gray-200 hover:bg-gray-300 border-transparent py-1 border-2 text-black px-2 my-1 overflow-hidden text-wrap line-clamp-1 transition-all duration-150 ease-linear"
												} key={topic.id} onClick={() => {
													if (topics.find((t) => t.id === topic.id)) {
														setTopics(topics.filter((t) => t.id !== topic.id));
													} else {
														setTopics([...topics, topic]);
													}
													setPage(1);
												}}>
													{topic.name}
												</button>
											)))}
										</div>
									</div>
									<div className="h-0.5 w-5/6 bg-gray-300 my-2"></div>
								</div>
							))
						}
					</div>
				</>
				}
			</div>
			<div className="w-2/3 flex flex-col min-h-0">
				{/* Course code and course name */}
				<div className="flex flex-col justify-center items-center text-black font-bold my-8 text-3xl text-wrap">
					{weeks.data.summary.course_code} - {weeks.data.summary.name}
				</div>

				<div className="grid grid-rows-10 grow min-h-0 text-gray-500 my-2 mx-4">
					{
						(exercises.data.exercises).map((exercise_summary: StudentExerciseSummary, index: number) => (
							<button key={index} className="flex flex-row grow w-full rounded-xl justify-center content-center bg-white border-2 border-transparent hover:bg-zinc-200 hover:border-2 hover:border-cyan-200 shadow my-1 py-2 transition-all duration-150 ease-linear"
								onClick={() => {
									if (!exercises.isLoading)
										window.location.href = `/semester/${semester_id}/course/${course_id}/exercise/${exercise_summary.id}`;
								}
								}
							>

								{/* This part should be replaced with a logo showing the status */}
								<div className="flex w-1/12 text-black justify-center items-center text-start pl-0">
									{exercise_summary.solve_status === 'solved' && <CircleCheckBig className='shrink-0 ml-2 stroke-green-700 h-6 w-6' />}
									{exercise_summary.solve_status === 'attempted' && <CircleDashed className='shrink-0 ml-2 stroke-yellow-500 h-6 w-6' />}
								</div>
								<div className="flex w-1/12 text-black justify-start items-center text-start pl-0">{exercise_summary.question_no}.</div>
								<div className="flex w-6/12 text-black justify-start items-center text-start overflow-hidden text-ellipsis line-clamp-1 px-1">
									<div className="flex-none w-fit text-start overflow-hidden text-ellipsis line-clamp-1">{exercise_summary.title}</div>
								</div>


								<div className="flex w-2/12 text-black justify-center items-center text-center px-1">
									{exercise_summary.is_reported && <div className="flex flex-grow text-center justify-center items-center rounded-md bg-white text-black border-2 border-orange-500 px-2 overflow-hidden text-ellipsis line-clamp-1">Reported</div>}
								</div>

								<div className="flex w-2/12 text-black justify-center items-center text-center px-1">
									<div className={getDifficultyStyle(exercise_summary.difficulty)}>{exercise_summary.difficulty}</div>
								</div>
							</button>
						))
					}
					{
						exercises.isLoading && (
							<div className="flex flex-col grow min-h-0 text-xl justify-center items-center text-gray-500 my-2">
								Loading...
							</div>
						)
					}
				</div>

				<div className="flex flex-row justify-center items-center my-4">
					{
						page > 1 ? (
							<button
								className={`w-24 shadow border border-gray-400 ${page <= 1 ? "bg-gray-400/50" : "bg-cyan-300 hover:bg-cyan-500"} text-black rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center`}
								onClick={() => setPage(page - 1)}
								disabled={page <= 1}
							>
								<ChevronLeft />
							</button>
						) : (
							<button className="w-24 bg-transparent rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center" disabled={true}>
								<ChevronLeft className="text-transparent" />
							</button>
						)
					}
					<div className="text-center mx-4 text-lg">{page} / {exercises.data.num_pages}</div>
					{
						page < exercises.data.num_pages ? (
							<button
								className={`w-24 shadow border border-gray-400 ${page >= exercises.data.num_pages ? "bg-gray-400/50" : "bg-cyan-300 hover:bg-cyan-500"} text-black rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center`}
								onClick={() => setPage(page + 1)}
								disabled={page >= exercises.data.num_pages}
							>
								<ChevronRight />
							</button>
						) : (
							<button className="w-24 bg-transparent rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center" disabled={true}>
								<ChevronRight className="text-transparent" />
							</button>
						)
					}
				</div>
			</div>
		</div >
	)
}