"use client"

import { InstructorExerciseList, InstructorExerciseSummary } from "@paice/types/exercise";
import { Plus, CheckCheck, ChevronLeft, ChevronRight } from 'lucide-react';
import { useState } from "react";
import NewQuestionGenerationWindow from "../NewQuestionGenerationWindow";
import useSWR from "swr";
import useSWRSubscription from "swr/subscription";
import Paice from "@paice/services/client";

export default function InstructorStudentMenu({ course_id, semester_id, visible }: {
    course_id: string, semester_id: number, visible: boolean
}) {
    const [exerciseListStage, setExerciseListStage] = useState("all");
    const [exerciseListPage, setExerciseListPage] = useState(1);
    const [modalOpen, setModalOpen] = useState(false);

    const { data, error } = useSWRSubscription(
        ["Instructor exercise list", course_id, exerciseListPage, exerciseListStage],
        (key, { next }) => {
            const [_, courseId, page, stage] = key;
            return Paice.getExerciseListInstructor(courseId, page, stage, (data) => {
                next(null, data); // Pass the data to SWR
            });
        }
    );

    if (!visible) {
        return (<></>)
    }

    if (error) {
        return (
            <div className='flex items-center justify-center'>
                <div className='text-lg'>Error: {error.message}</div>
            </div>
        )
    }

    if (!data) {
        return (
            <div className='flex items-center justify-center'>
                <div className='text-lg'>Loading...</div>
            </div>
        )
    }

    const getIcon = (status: string) => {
        switch (status) {
            case "published":
                return "/published.svg";
            case "draft_round1":
                return "/first_draft.svg";
            case "draft_round2":
                return "/second_draft.svg";
            case "unpublished":
                return "/unpublished.svg";
            default:
                return "/published.svg";
        }
    }

    // @Jackylkk2003 This part missing the filter to show first draft, second draft, unpublished, published filter
    // cause this is for draft and real exercise menu page (task 31 & 33)
    return (
        <>
            <div className="flex flex-row justify-between items-center my-1">
                {/* Left Button */}
                <div className="flex flex-none items-center mr-4 justify-self-end">
                    <div className="flex flex-col place-content-center items-center w-28">
                        <div className="">All</div>
                        <button
                            onClick={() => {
                                setExerciseListStage("all");
                                setExerciseListPage(1);
                            }}>
                            <img
                                className={`w-12 h-12 ${exerciseListStage === "all" ? "opacity-100" : "hover:opacity-60 opacity-30"}`}
                                src="/all.svg"
                                alt="All" />
                        </button>
                    </div>
                </div>

                {/* Middle Buttons */}
                <div className="flex flex-row justify-center items-center space-x-4">
                    <div className="flex flex-col place-content-center items-center w-28">
                        <div className="">1st Draft</div>
                        <button
                            onClick={() => {
                                setExerciseListStage("draft_round1");
                                setExerciseListPage(1);
                            }}>
                            <img
                                className={`w-12 h-12 ${exerciseListStage === "draft_round1" ? "opacity-100" : "hover:opacity-60 opacity-30"}`}
                                src="/first_draft.svg"
                                alt="1st Draft" />
                        </button>
                    </div>

                    <div className="flex flex-col place-content-center items-center w-28">
                        <div className="">2nd Draft</div>
                        <button
                            onClick={() => {
                                setExerciseListStage("draft_round2");
                                setExerciseListPage(1);
                            }}>
                            <img
                                className={`w-12 h-12 ${exerciseListStage === "draft_round2" ? "opacity-100" : "hover:opacity-60 opacity-30"}`}
                                src="/second_draft.svg"
                                alt="2nd Draft" />
                        </button>
                    </div>

                    <div className="flex flex-col place-content-center items-center w-28">
                        <div className="">Unpublished</div>
                        <button
                            onClick={() => {
                                setExerciseListStage("unpublished");
                                setExerciseListPage(1);
                            }}>
                            <img
                                className={`w-12 h-12 ${exerciseListStage === "unpublished" ? "opacity-100" : "hover:opacity-60 opacity-30"}`}
                                src="/unpublished.svg"
                                alt="Unpublished" />
                        </button>
                    </div>

                    <div className="flex flex-col place-content-center items-center w-28">
                        <div className="">Published</div>
                        <button
                            onClick={() => {
                                setExerciseListStage("published");
                                setExerciseListPage(1);
                            }}>
                            <img
                                className={`w-12 h-12 ${exerciseListStage === "published" ? "opacity-100" : "hover:opacity-60 opacity-30"}`}
                                src="/published.svg"
                                alt="Published" />
                        </button>
                    </div>
                </div>

                {/* Right Button */}
                <div className="flex flex-none justify-end items-center ml-4">
                    <button
                        className="flex-grow shadow border border-gray-400 bg-green-300 hover:bg-green-400 text-black rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center"
                        onClick={() => setModalOpen(true)}
                    >
                        <Plus className="mr-2" />New Question Set
                    </button>
                </div>
            </div>

            <NewQuestionGenerationWindow course_id={course_id} semester_id={semester_id} modalOpen={modalOpen} setModalOpen={setModalOpen} />

            <div className="flex flex-row justify-around content-center pt-1">
                <div className="w-1/12 justify-center items-center text-center"></div>
                <div className="w-1/12 justify-center items-center text-center">Exercise no.</div>
                <div className="w-3/12 justify-center items-center text-center">Title</div>
                <div className="w-3/12 justify-center items-center text-center">Topic</div>
                <div className="w-2/12 justify-center items-center text-center">Difficulty</div>
                <div className="w-1/12 justify-center items-center text-center">Pass Rate (%)</div>
                <div className="w-1/12 justify-center items-center text-center">No. Issues</div>
                {/* <div className="w-2/12 justify-center items-center text-center">Issues</div> */}
            </div>
            <div className="grid grid-rows-10 overflow-y-auto min-h-0 grow w-full">
                {data.exercises.map((exercise: InstructorExerciseSummary, index: number) => (
                    <button key={index} className="flex flex-row grow justify-around content-center items-center text-sm md:text-base my-1 shadow rounded-lg w-full bg-white border-2 border-transparent hover:bg-zinc-200 hover:border-2 hover:border-cyan-200 transition-all duration-150 ease-linear"
                        onClick={() => {
                            if (data)
                                window.location.href = `/semester/${semester_id}/course/${course_id}/draft_exercise/${exercise.id}`;
                        }
                        }>
                        {/* For Jacky: exercise.status column will be replaced by a n icon showing the publishing status of that exercise */}
                        <div className="flex w-1/12 justify-center items-center place-content-center text-center pl-2">
                            <img
                                className={`w-8 h-8 opacity-100`}
                                src={getIcon(exercise.release_status)}
                                alt={exercise.release_status} />
                        </div>
                        <div className="w-1/12 justify-center items-center text-center pl-2">{exercise.question_no}.</div>
                        <div className="w-3/12 justify-center items-center text-center pl-2 overflow-hidden text-ellipsis line-clamp-1">{exercise.title}</div>
                        <div className="w-3/12 justify-center items-center text-center pl-2 overflow-hidden text-ellipsis line-clamp-1">{exercise.topic}</div>
                        <div className="w-2/12 justify-center items-center text-center pl-2">{exercise.difficulty}</div>
                        <div className="w-1/12 justify-center items-center text-center pl-2">{(exercise.pass_rate === undefined || exercise.pass_rate === null) ? "N/A" : exercise.pass_rate}</div>
                        <div className="w-1/12 justify-center items-center text-center pl-2">{exercise.report_count}</div>
                        {/* <div className="w-2/12 justify-center items-center text-start pl-2">{exercise.issues}</div> */}
                    </button>
                ))}
            </div>

            <div className="flex flex-row justify-center items-center my-4">
                {
                    exerciseListPage > 1 ? (
                        <button
                            className={`w-24 shadow border border-gray-400 ${exerciseListPage <= 1 ? "bg-gray-400/50" : "bg-cyan-300 hover:bg-cyan-500"} text-black rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center`}
                            onClick={() => setExerciseListPage(exerciseListPage - 1)}
                            disabled={exerciseListPage <= 1}
                        >
                            <ChevronLeft />
                        </button>
                    ) : (
                        <button className="w-24 bg-transparent rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center" disabled={true}>
                            <ChevronLeft className="text-transparent" />
                        </button>
                    )
                }
                <div className="text-center mx-4 text-lg">{exerciseListPage} / {data.num_pages}</div>
                {
                    exerciseListPage < data.num_pages ? (
                        <button
                            className={`w-24 shadow border border-gray-400 ${exerciseListPage >= data.num_pages ? "bg-gray-400/50" : "bg-cyan-300 hover:bg-cyan-500"} text-black rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center`}
                            onClick={() => setExerciseListPage(exerciseListPage + 1)}
                            disabled={exerciseListPage >= data.num_pages}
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
        </>
    )
}