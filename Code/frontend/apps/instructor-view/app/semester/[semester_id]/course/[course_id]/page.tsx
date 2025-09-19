"use client"

import React from 'react'

import { useState } from 'react';

import Typography from '@mui/material/Typography';
import Breadcrumbs from '@mui/material/Breadcrumbs';
import Link from '@mui/material/Link';

import Paice from '@paice/services/client';
import useSWR from 'swr';
import { useParams } from 'next/navigation';

import InstructorStudentList from "@paice/design/components/InstructorStudentList/index"
import InstructorExerciseMenu from "@paice/design/components/InstructorExerciseMenu/index"
import InstructorTopicListView from "@paice/design/components/InstructorTopicListView/index"
import InstructorTopicListEdit from "@paice/design/components/InstructorTopicListEdit/index"
import useSWRImmutable from 'swr/immutable';

export default function Page() {

    const params = useParams();
    const semester_id = parseInt(params.semester_id as string);
    const course_id = params.course_id as string;

    // const [needFetch, setNeedFetch] = useState(true);

    // const { data, error, isLoading, mutate } = useSWR(
    //     ["Instructor course", course_id],
    //     needFetch ? ([key, args]: [key: string, args: number]) => Paice.getInstructorCourseMenu(args) : null,
    //     {
    //         suspense: true, fallbackData: {
    //             courseInfoInstructor: Paice.getDummyCourseInfoInstructor(),
    //             exerciseListInstructor: Paice.getDummyExerciseListInstructor(),
    //             studentList: Paice.getDummyStudentList(),
    //         }
    //     }
    // );

    // if (needFetch && !isLoading) {
    //     setNeedFetch(false);
    // }

    // const { courseInfoInstructor, exerciseListInstructor, studentList } = data;

    const course_info = useSWR(
        ["Instructor course info", course_id, semester_id],
        ([key, courseId, semesterId]: [key: string, courseId: string, semesterId: number]) => Paice.getCourseInfoInstructor(courseId, semesterId),
        {
            suspense: true, fallbackData: Paice.getDummyCourseInfoInstructor()
        }
    )

    const [mode, setMode] = useState("view");
    const [highlightedTab, setHighlightedTab] = useState("exercises");

    const getTabStyles = (tabValue: string) => {
        return highlightedTab === tabValue
            ? "w-1/3 justify-center items-center text-center rounded-full shadow bg-white transition-all duration-150 ease-linear"
            : "w-1/3 justify-center items-center text-center rounded-full bg-gray-200 transition-all duration-150 ease-linear";
    }

    return (
        <>
            <div className="flex flex-col px-36 grow min-h-0">

                <div className="flex flex-row justify-start items-center my-2">
                    <Breadcrumbs aria-label="breadcrumb">
                        <Link underline="hover" color="inherit" href="/">
                            Home
                        </Link>
                        <Typography sx={{ color: 'text.primary' }}>
                            {course_info.data.summary.course_code}
                        </Typography>
                    </Breadcrumbs>
                </div>

                <div className="flex flex-row justify-start items-center my-2">
                    <div className="text-2xl font-semibold">{course_info.data.summary.course_code} {course_info.data.summary.name}</div>
                </div>

                <div className="flex flex-row rounded-full justify-around content-center shadow border-4 bg-gray-200 border-gray-200">
                    <button className={getTabStyles("topics")} onClick={() => { setHighlightedTab("topics") }}>Topics</button>
                    <button className={getTabStyles("exercises")} onClick={() => { setHighlightedTab("exercises") }}>Exercises</button>
                    <button className={getTabStyles("students")} onClick={() => { setHighlightedTab("students") }}>Students</button>
                </div>

                <div className="flex flex-col grow min-h-0">
                    <InstructorTopicListView course_id={course_id} semester_id={semester_id} visible={(highlightedTab === "topics") && (mode === "view")} setMode={setMode} />
                    <InstructorTopicListEdit course_id={course_id} semester_id={semester_id} visible={(highlightedTab === "topics") && (mode === "edit")} setMode={setMode} />
                    <InstructorExerciseMenu course_id={course_id} semester_id={semester_id} visible={highlightedTab === "exercises"} />
                    <InstructorStudentList course_id={course_id} visible={highlightedTab === "students"} />
                </div>

            </div>
        </>
    )


}