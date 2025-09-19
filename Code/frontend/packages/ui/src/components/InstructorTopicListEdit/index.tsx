"use client"

import { useState } from 'react';

import { CourseInfoInstructor } from "@paice/types/course";
import { WeekTopicSummaryInstructor } from "@paice/types/topic";
import { WeekScheduleSummaryInstructor } from "@paice/types/week_schedule";

import { Pencil, Trash2, RotateCcw, Plus, Save, CircleX, Check, CircleCheck, SaveIcon } from 'lucide-react';
import { Description, Dialog, DialogPanel, DialogTitle, Input } from '@headlessui/react'
import useSWR from 'swr';
import useSWRImmutable from 'swr/immutable';
import Paice from '@paice/services/client';

export default function InstructorTopicListView({ course_id, semester_id, visible, setMode }: {
    course_id: string, semester_id: number, visible: boolean, setMode: (mode: string) => void
}) {
    const { data, error, isLoading, mutate } = useSWR(
        ["Instructor course info immutable", course_id, semester_id],
        ([key, courseId, semesterId]: [key: string, courseId: string, semesterId: number]) => Paice.getCourseInfoInstructor(courseId, semesterId),
        {
            suspense: true, fallbackData: Paice.getDummyCourseInfoInstructor(),
            revalidateOnFocus: false, revalidateOnReconnect: false
        }
    )

    const [deletedTopics, setDeletedTopics] = useState<WeekScheduleSummaryInstructor[]>([])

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

    const handleSave = async () => {
        const res = await Paice.instructorUpdateTopic(semester_id, course_id, data.schedules, deletedTopics);
        if (res.ok) {
            alert("Topics saved successfully");
            setDeletedTopics([]);
            setMode("view");
            mutate(data, { revalidate: true });
        } else {
            alert("Failed to save topics, status code: " + res.status);
            throw new Error("Failed to save topics, status code: " + res.status);
        }
    }

    const onSave = () => {
        handleSave();
        setDeletedTopics([]);
        setMode("view");
    }
    const onCancel = () => {
        mutate(data, { revalidate: true });
        setDeletedTopics([]);
        setMode("view");
    }

    return (
        <div className="flex flex-col mt-1 overflow-y-auto min-h-0">
            {/* <button className="self-end rounded-full shadow border border-gray-400 bg-fuchsia-300 hover:bg-fuchsia-400 w-36 px-4 py-1 my-2 flex justify-center"
                onClick={() => {
                    setMode("edit");
                }}>
                <SaveIcon className="mr-2" />Edit
            </button> */}
            <div className='flex justify-between gap-4 self-end'>
                <div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-gray-300 hover:bg-gray-400 w-36 px-4 py-1 my-2 flex justify-center"
                    onClick={onCancel}>
                    <CircleX className="mr-2" />Cancel</button></div>

                <div className="flex flex-wrap"><button className="rounded-full shadow border border-gray-400 bg-green-300 hover:bg-green-400 w-36 px-4 py-1 my-2 flex justify-center"
                    onClick={onSave}>
                    <Save className="mr-2" />Save</button></div>
            </div>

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
                                        <div className="w-2/12 justify-center items-center text-center pl-2">Delete</div>
                                    </div>

                                    {(week.topics).map((topic: WeekTopicSummaryInstructor, index2: number) => (

                                        <div key={index2} className={`flex flex-row justify-around content-center py-2 my-2 shadow rounded-lg ${topic.id === -1 ? "bg-yellow-50/50" : "bg-white"}`}>
                                            <div className="w-5/12 justify-center items-center text-center pl-2 overflow-hidden text-ellipsis line-clamp-1">
                                                <Input name="topic" type="text" placeholder="" className={`w-full rounded-lg shadow border border-gray-400 bg-transparent px-2 my-1 items-center justify-center text-left flex`} value={topic.name} onChange={(e) => {
                                                    const updatedTopics = week.topics.map((t, i) =>
                                                        i === index2 ? { ...t, name: e.target.value } : t
                                                    );
                                                    const updatedSchedule = data.schedules.map((w, i) =>
                                                        i === index ? { ...w, topics: updatedTopics } : w
                                                    );
                                                    mutate({ ...data, schedules: updatedSchedule }, { revalidate: false });
                                                }} />
                                            </div>
                                            <div className="w-3/12 justify-center items-center text-center pl-2">{topic.published_exercise_count}</div>
                                            <div className="w-2/12 justify-center items-center text-center pl-2">{topic.draft_exercise_count}</div>
                                            <div className="w-2/12 justify-center flex items-center text-center pl-2">
                                                <button className='flex justify-center'
                                                    onClick={
                                                        () => {
                                                            const deletedTopic = week.topics[index2]!
                                                            const updatedTopics = week.topics.filter((t, idx) => idx !== index2);
                                                            const updatedSchedule = data.schedules.map((w, i) =>
                                                                i === index ? { ...w, topics: updatedTopics } : w
                                                            );
                                                            if (topic.id != -1)
                                                                setDeletedTopics([...deletedTopics, { week_no: week.week_no, topics: [deletedTopic] }]);
                                                            mutate({ ...data, schedules: updatedSchedule }, { revalidate: false });
                                                        }
                                                    }
                                                >
                                                    <Trash2 className='stroke-red-500' />
                                                </button>
                                            </div>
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

                                    <button className='flex flex-row justify-start items-center my-4 border-2 border-dashed border-neutral-400/50 bg-white hover:bg-zinc-100 text-black rounded-full px-2 py-1.5'
                                        onClick={
                                            () => {
                                                const newTopic = {
                                                    draft_exercise_count: 0,
                                                    id: -1,
                                                    name: '',
                                                    pass_rate: 0,
                                                    published_exercise_count: 0,
                                                };
                                                const updatedTopics = [...week.topics, newTopic];
                                                const updatedSchedule = data.schedules.map((w, i) =>
                                                    i === index ? { ...w, topics: updatedTopics } : w
                                                );
                                                mutate({ ...data, schedules: updatedSchedule }, { revalidate: false });
                                            }
                                        }>
                                        <Plus className='stroke-blue-500' />
                                        <span className='text-blue-500'>Add Topic</span>
                                    </button>
                                </>
                            ) :
                            (
                                <button className='flex flex-row justify-start items-center my-4 border-2 border-dashed border-neutral-400/50 bg-white hover:bg-zinc-100 text-black rounded-full px-2 py-1.5'
                                    onClick={
                                        () => {
                                            const newTopic = {
                                                draft_exercise_count: 0,
                                                id: -1,
                                                name: '',
                                                pass_rate: 0,
                                                published_exercise_count: 0,
                                            };
                                            const updatedTopics = [newTopic];
                                            const updatedSchedule = data.schedules.map((w, i) =>
                                                i === index ? { ...w, topics: updatedTopics } : w
                                            );
                                            mutate({ ...data, schedules: updatedSchedule }, { revalidate: false });
                                        }
                                    }>
                                    <Plus className='stroke-blue-500' />
                                    <span className='text-blue-500'>Add Topic</span>
                                </button>
                            )}
                </div>
            ))}
            <div className="h-0.5 w-5/6 bg-gray-300 my-2"></div>
            <div className="flex flex-row justify-start items-center my-4">
                <div className="text-xl font-medium">Deleted Topics</div>
            </div>
            <div className="flex flex-row justify-around content-center mt-1">
                <div className="w-1/12 justify-center items-center text-center pl-2">Week</div>
                <div className="w-4/12 justify-center items-center text-center pl-2">Topic Name</div>
                <div className="w-3/12 justify-center items-center text-center pl-2">Published Exercises</div>
                <div className="w-2/12 justify-center items-center text-center pl-2">Draft Exercises</div>
                <div className="w-2/12 justify-center items-center text-center pl-2">Restore</div>
            </div>
            {
                deletedTopics.map((week: WeekScheduleSummaryInstructor, index: number) => (
                    <div key={index} className="flex flex-row justify-around content-center py-2 my-2 shadow rounded-lg bg-white">
                        <div className="w-1/12 justify-center items-center text-center pl-2">{week.week_no}</div>
                        <div className="w-4/12 justify-center items-center text-center pl-2 overflow-hidden text-ellipsis line-clamp-1">{week.topics[0]!.name}</div>
                        <div className="w-3/12 justify-center items-center text-center pl-2">{week.topics[0]!.published_exercise_count}</div>
                        <div className="w-2/12 justify-center items-center text-center pl-2">{week.topics[0]!.draft_exercise_count}</div>
                        <div className="w-2/12 justify-center flex items-center text-center">
                            <button className='flex justify-center'
                                onClick={
                                    () => {
                                        const updatedSchedule = data.schedules.map((w, i) =>
                                            w.week_no === week.week_no ? { ...w, topics: [...w.topics, week.topics[0]!] } : w
                                        )
                                        const updatedDeletedTopics = deletedTopics.filter((w, i) =>
                                            i !== index
                                        );
                                        setDeletedTopics(updatedDeletedTopics);
                                        mutate({ ...data, schedules: updatedSchedule }, { revalidate: false });
                                    }
                                }>
                                <RotateCcw />
                            </button>
                        </div>
                    </div>
                ))
            }
        </div>
    )
}