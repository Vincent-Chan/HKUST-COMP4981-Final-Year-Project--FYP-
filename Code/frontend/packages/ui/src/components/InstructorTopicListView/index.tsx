"use client"

import Paice from "@paice/services/client";
import { CourseInfoInstructor } from "@paice/types/course";
import { WeekTopicSummaryInstructor } from "@paice/types/topic";
import { WeekScheduleSummaryInstructor } from "@paice/types/week_schedule";
import { FilePen } from "lucide-react";
import useSWR, { SWRResponse } from "swr";

export default function InstructorTopicListView({ course_id, semester_id, visible, setMode }: {
    course_id: string, semester_id: number, visible: boolean, setMode: (mode: string) => void
}) {
    const { data, error, isLoading } = useSWR(
        ["Instructor course info", course_id, semester_id],
        ([key, courseId, semesterId]: [key: string, courseId: string, semesterId: number]) => Paice.getCourseInfoInstructor(courseId, semesterId),
        {
            suspense: true, fallbackData: Paice.getDummyCourseInfoInstructor(),
        }
    )

    if (!visible) {
        return (<></>)
    }

    if (isLoading) {
        return (
            <div className='flex items-center justify-center'>
                <div className='text-lg'>Loading...</div>
            </div>
        )
    }

    return (
        <div className="flex flex-col mt-1 overflow-y-auto min-h-0">
            <button className="self-end rounded-full shadow border border-gray-400 bg-fuchsia-300 hover:bg-fuchsia-400 w-36 px-4 py-1 my-2 flex justify-center"
                onClick={() => {
                    setMode("edit");
                }}>
                <FilePen className="mr-2" />Edit
            </button>

            {data.schedules.map((week: WeekScheduleSummaryInstructor, index: number) => (
                <div key={index}>
                    <div className="flex flex-row justify-start items-center mt-2 mb-1">
                        <div className="text-xl font-medium">Week {week.week_no}</div>
                    </div>


                    {
                        (week?.topics)?.length > 0 ?
                            // courseTopics.filter(topic => topic.week === wk).length > 0 ? 
                            (
                                <>
                                    <div className="flex flex-row justify-around content-center mt-1">
                                        <div className="w-5/12 justify-center items-center text-center pl-2">Topic Name</div>
                                        <div className="w-3/12 justify-center items-center text-center pl-2">Published Exercises</div>
                                        <div className="w-2/12 justify-center items-center text-center pl-2">Draft Exercises</div>
                                        <div className="w-2/12 justify-center items-center text-center pl-2">Pass Rate (%)</div>
                                    </div>

                                    {(week.topics).map((topic: WeekTopicSummaryInstructor, index2: number) => (

                                        <div key={index2} className="flex flex-row justify-around content-center py-2 my-2 shadow rounded-lg bg-white">
                                            <div className="w-5/12 justify-center items-center text-center pl-2 overflow-hidden text-ellipsis line-clamp-1">{topic.name}</div>
                                            <div className="w-3/12 justify-center items-center text-center pl-2">{topic.published_exercise_count}</div>
                                            <div className="w-2/12 justify-center items-center text-center pl-2">{topic.draft_exercise_count}</div>
                                            <div className="w-2/12 justify-center items-center text-center pl-2">{(topic.pass_rate === null || topic.pass_rate === undefined) ? "N/A" : topic.pass_rate}</div>
                                        </div>

                                        // (topic.week === wk &&
                                        //     <div className="flex flex-row justify-around content-center py-1 my-2 shadow rounded-lg bg-white">
                                        //         <div className="w-5/12 justify-center items-center text-start pl-2 overflow-hidden text-ellipsis line-clamp-1">{topic.topicName}</div>
                                        //         <div className="w-3/12 justify-center items-center text-start pl-2">{topic.publishExercise}</div>
                                        //         <div className="w-2/12 justify-center items-center text-start pl-2">{topic.draftExercise}</div>
                                        //         <div className="w-2/12 justify-center items-center text-start pl-2">{topic.passRate}</div>
                                        //     </div>
                                        // )
                                    ))}
                                </>
                            ) :
                            (
                                <div className="flex flex-row justify-center pl-2 items-center py-2 text-sm text-neutral-400 text-center">No topics in this week</div>
                            )}
                </div>
            ))}

            {/* Week 1
                <div className="flex flex-row justify-start items-center my-4">
                    <div className="text-xl font-medium">Week 1</div>
                </div>
                <div className="flex flex-row justify-around content-center py-2 overflow-y-auto">
                    <div className="w-5/12 justify-center items-center text-start pl-2">Topic Name</div>
                    <div className="w-3/12 justify-center items-center text-start pl-2">Published Exercises</div>
                    <div className="w-2/12 justify-center items-center text-start pl-2">Draft Exercises</div>
                    <div className="w-2/12 justify-center items-center text-start pl-2">Pass Rate (%)</div>
                </div>
                {courseTopics.map((topic, index) => (
                    (topic.week === 1 &&
                        <div className="flex flex-row justify-around content-center py-1 my-2 shadow rounded-lg bg-white">
                            <div className="w-5/12 justify-center items-center text-start pl-2 overflow-hidden text-ellipsis line-clamp-1">{topic.topicName}</div>
                            <div className="w-3/12 justify-center items-center text-start pl-2">{topic.publishExercise}</div>
                            <div className="w-2/12 justify-center items-center text-start pl-2">{topic.draftExercise}</div>
                            <div className="w-2/12 justify-center items-center text-start pl-2">{topic.passRate}</div>
                        </div>
                    )

                ))} */}

        </div>
    )
}