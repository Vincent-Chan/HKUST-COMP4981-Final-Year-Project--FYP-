"use client";
import Paice from '@paice/services/client';
import useSWR from 'swr';
import { useParams } from 'next/navigation';

import React from 'react';
import ReactDOM from 'react-dom';

import { useState } from 'react';

import { CourseSummary } from "@paice/types/course"
import { RecommendedExerciseSummary } from "@paice/types/exercise"
import { StudentStatisticsSummary } from "@paice/types/statistics"


export default function Page() {
    const params = useParams();
    const semester_id = parseInt(params.semester_id as string);

    const courseList = useSWR(
        ["Student course list", semester_id],
        ([key, semester]: [key: string, semester: number]) => Paice.getStudentCourseList(semester),
        { suspense: true, fallbackData: Paice.getDummyStudentCourseList() }
    )
    const recommendedExercise = useSWR(
        ["Student recommended exercise", semester_id],
        ([key, semester]: [key: string, semester: number]) => Paice.getStudentRecommendedExercise(semester),
        { suspense: true, fallbackData: Paice.getDummyStudentRecommendedExercise() }
    )
    const statistics = useSWR(
        ["Student statistics", semester_id],
        ([key, semester]: [key: string, semester: number]) => Paice.getStudentStatistics(semester),
        { suspense: true, fallbackData: Paice.getDummyStudentStatistics() }
    )


    const getDifficultyStyle = (difficulty: string) => {
        switch (difficulty) {
            case 'Easy':
                return "flex-none rounded-md bg-lime-600 text-white w-1/6 px-2 py-1 ml-2 my-1 overflow-hidden text-ellipsis line-clamp-1";
                break;

            case 'Medium':
                return "flex-none rounded-md bg-amber-500 text-white w-1/6 px-2 py-1 ml-2 my-1 overflow-hidden text-ellipsis line-clamp-1";
                break;

            case 'Hard':
                return "flex-none rounded-md bg-red-600 text-white w-1/6 px-2 py-1 ml-2 my-1 overflow-hidden text-ellipsis line-clamp-1";
                break;

            default:
                return "flex-none rounded-md bg-lime-600 text-white w-1/6 px-2 py-1 ml-2 my-1 overflow-hidden text-ellipsis line-clamp-1";
                break;

        }

    }

    return (
        <div className="grid grid-cols-10 gap-2 h-full overflow-y-auto">
            <div className="flex flex-col col-span-2 bg-white border-r-2 border-gray-300">
                <div className="flex justify-center content-center flex-col">
                    <div className="flex text-xl justify-center content-center text-gray-500 my-4">Courses</div>

                    {(courseList.data).map((item: CourseSummary, index: number) => (
                        <button key={index} className="flex text-lg justify-center content-center text-black my-2" onClick={
                            () => {
                                if (!courseList.isLoading)
                                    window.location.href = `/semester/${semester_id}/course/${item.id}`;
                            }
                        }>
                            {item.course_code}
                        </button>
                    ))}

                </div>
            </div>

            <div className="flex flex-col col-span-6 px-4">
                <div className="grid flex-col pt-0 pb-8 overflow-y-auto">

                    <div className="flex justify-start text-3xl text-black my-8 font-semibold w-full text-start">Courses</div>

                    {/* different course buttons */}
                    <div className="grid grid-cols-3 justify-start gap-10">

                        {(courseList.data).map((item: CourseSummary, index: number) => (
                            <button key={index} onClick={
                                () => {
                                    if (!courseList.isLoading)
                                        window.location.href = `/semester/${semester_id}/course/${item.id}`;
                                }
                            }>
                                <div className="flex flex-col rounded-2xl bg-white border-2 border-transparent hover:bg-zinc-200 hover:border-2 hover:border-cyan-200 shadow w-full h-30 py-4 px-3 transition-all duration-150 ease-linear">
                                    <div className="flex text-black text-xl font-medium">{item.course_code}</div>
                                    <p className="text-black text-base overflow-hidden text-left text-wrap w-full h-12 text-ellipsis line-clamp-2">
                                        {item.name}
                                    </p>
                                </div>
                            </button>
                        ))}

                    </div>

                    <div className="flex justify-start text-3xl text-black my-8 font-semibold">Questions In Progress</div>

                    <div className="grid grid-cols-1 justify-start gap-5">

                        {recommendedExercise.data ?
                            <>
                                {(recommendedExercise.data).map((item: RecommendedExerciseSummary, index: number) => (
                                    <button key={index} onClick={
                                        () => {
                                            if (!recommendedExercise.isLoading)
                                                window.location.href = `/semester/${semester_id}/course/${item.course_id}/exercise/${item.exercise_id}`;
                                        }
                                    }>
                                        <div className="flex flex-col rounded-2xl bg-white border-2 border-transparent hover:bg-zinc-200 hover:border-2 hover:border-cyan-200 shadow w-full h-30 pt-2 pb-2 px-3">
                                            <div className="flex flex-row justify-between">
                                                <div className="flex text-black text-xl font-medium">{item.title}</div>
                                                <div className="flex text-slate-500 text-lg font-normal">Last Attempted: {item.last_attempted_time}</div>
                                            </div>

                                            <div className="flex flex-row justify-between">
                                                <div className="flex-none rounded-md bg-cyan-500 text-white w-1/6 px-2 py-1 mr-2 my-1 overflow-hidden text-ellipsis line-clamp-1">{item.course_code}</div>
                                                <div className="flex-none rounded-md bg-orange-400 text-white w-1/2 px-2 py-1 mx-2 my-1 overflow-hidden text-ellipsis line-clamp-1">{item.topic}</div>
                                                <div className={getDifficultyStyle(item.difficulty)}>{item.difficulty}</div>
                                            </div>
                                        </div>

                                    </button>
                                ))}
                            </> :
                            <div className="rounded-2xl bg-white shadow w-full h-30 pt-2 pb-2 px-3 text-gray-400 text-xl text-center font-medium">
                                No unsolved questions
                            </div>
                        }

                    </div>


                </div>
            </div>

            <div className="flex flex-col col-span-2 bg-white border-l-2 border-gray-300">
                <div className="flex justify-center content-center flex-col">
                    <div className="flex text-xl justify-center content-center text-black mt-4 mb-2">Exercises Done Total</div>
                    <div className="flex flex-row justify-center content-center rounded-lg bg-gray-200 text-black text-2xl mx-8 mb-4 px-8 py-4">{statistics.data.total_solve_count}</div>

                    <div className="flex text-xl justify-center content-center text-black mt-4 mb-2">Exercises Done Today</div>
                    <div className="flex flex-row justify-center content-center rounded-lg bg-gray-200 text-black text-2xl mx-8 mb-4 px-8 py-4">{statistics.data.today_solve_count}</div>
                </div>


            </div>
        </div>
    )
}