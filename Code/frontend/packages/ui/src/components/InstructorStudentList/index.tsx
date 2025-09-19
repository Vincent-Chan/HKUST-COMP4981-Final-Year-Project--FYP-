"use client"

import Paice from "@paice/services/client";
import { StudentList } from "@paice/types/student_list";
import { StudentInfoSummary } from "@paice/types/user_info";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { useState } from "react";
import useSWR from "swr";

export default function InstructorStudentList({ course_id, visible }: { course_id: string, visible: boolean }) {
    const [page, setPage] = useState(1);
    const { data, error, isLoading } = useSWR(
        ["Instructor student list", course_id, page],
        ([key, courseId, page]: [key: string, courseId: string, page: number]) => Paice.getStudentList(courseId, page),
        {
            suspense: true, fallbackData: Paice.getDummyStudentList(),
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
        <>
            <div className="flex flex-row justify-around content-center pt-1">
                <div className="w-1/3 justify-center items-center text-center pl-2">Name</div>
                <div className="w-1/3 justify-center items-center text-center pl-2">Email</div>
                {/* <div className="w-1/4 justify-center items-center text-center pl-2">ID</div> */}
                <div className="w-1/3 justify-center items-center text-center pl-2">Major</div>
            </div>

            <div className="grid grid-rows-10 grow overflow-y-auto min-h-0">
                {data.students.map((studentInfo: StudentInfoSummary, index: number) => (
                    <div key={index} className="flex flex-row justify-around content-center items-center my-1 shadow rounded-lg bg-white">
                        <div className="w-1/3 justify-center items-center text-center pl-2">{studentInfo.name}</div>
                        <div className="w-1/3 justify-center items-center text-center pl-2">{studentInfo.email}</div>
                        {/* <div className="w-1/4 justify-center items-center text-center pl-2">{studentInfo.id}</div> */}
                        {/* @Jackylkk2003 any idea to show the majors (i.e., student with more than one major is this narrow space?) */}
                        <div className="w-1/3 justify-center items-center text-center pl-2">{studentInfo.major.join(", ")}</div>
                    </div>
                ))}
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
                <div className="text-center mx-4 text-lg">{page} / {data.num_pages}</div>
                {
                    page < data.num_pages ? (
                    <button
                        className={`w-24 shadow border border-gray-400 ${page >= data.num_pages ? "bg-gray-400/50" : "bg-cyan-300 hover:bg-cyan-500"} text-black rounded-full mx-1.5 my-1 px-2 py-1.5 flex items-center justify-center`}
                        onClick={() => setPage(page + 1)}
                        disabled={page >= data.num_pages}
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