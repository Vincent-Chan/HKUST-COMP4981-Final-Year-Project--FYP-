"use client";

import Paice from '@paice/services/client';
import useSWR from 'swr';
import { useParams } from 'next/navigation';


import { useState } from 'react';
import { CourseSummaryInstructor } from '@paice/types/course';

export default function Page() {
    const params = useParams();
    const semester_id = parseInt(params.semester_id as string);

    const { data, error, isLoading, mutate } = useSWR(
        ["Instructor course list", semester_id],
        ([key, args]: [key: string, args: number]) => Paice.getInstructorCourseList(args),
        { suspense: true, fallbackData: Paice.getDummyInstructorCourseList() }
    )

    return (
        <div className="flex flex-col px-32 py-8 justify-start content-start overflow-y-auto">


            <div className="flex justify-start text-3xl text-black my-8 font-semibold">Courses</div>

            {/* different course buttons */}
            <div className="grid grid-cols-3 xl:grid-cols-4 justify-start gap-10">
                {
                    // (courseMenu.menuItems).map((item: InstructorMainMenuItem, index: number) =>(
                    //     <button key={index}>
                    //     <div className="flex flex-col rounded-2xl bg-white hover:bg-zinc-200 shadow w-full h-48 py-4 px-3">
                    //         <div className="flex text-black text-xl font-medium">{item.courseCode}</div>
                    //         <p className="text-black text-base overflow-hidden text-left text-wrap w-full h-12 text-ellipsis line-clamp-2">
                    //             {item.name}
                    //         </p>
                    //         <div className="flex grow"></div>
                    //         <div className="flex text-zinc-500/75 text-sm">Reported Issues: {item.statistics.issueCount}</div>
                    //         <div className="flex text-zinc-500/75 text-sm">Unpublished Questions: {item.statistics.unpublishedExerciseCount}</div>
                    //         <div className="flex text-zinc-500/75 text-sm">Questions to be Reviewed: {item.statistics.reviewExerciseCount}</div>
                    //     </div>
                    //     </button>
                    // ))

                    data.map((item: CourseSummaryInstructor, index: number) => (
                        <button key={index} onClick={() => {
                            if (!isLoading)
                                window.location.href = `/semester/${semester_id}/course/${item.id}`;
                        }}>
                            <div className="flex flex-col rounded-2xl bg-white border-2 border-transparent hover:bg-zinc-200 hover:border-2 hover:border-cyan-200 shadow w-full h-48 py-4 px-3">
                                <div className="flex text-black text-xl font-medium">{item.course_code}</div>
                                <p className="text-black text-base overflow-hidden text-left text-wrap w-full h-12 text-ellipsis line-clamp-2">
                                    {item.name}
                                </p>
                                <div className="flex grow"></div>
                                <div className="flex text-zinc-500/75 text-sm">Reported Issues: {item.statistics.issue_count}</div>
                                <div className="flex text-zinc-500/75 text-sm">Unpublished Questions: {item.statistics.unpublished_exercise_count}</div>
                                <div className="flex text-zinc-500/75 text-sm">Questions to be Reviewed: {item.statistics.review_exercise_count}</div>
                            </div>
                        </button>
                    ))
                }
            </div>

        </div>
    )
}