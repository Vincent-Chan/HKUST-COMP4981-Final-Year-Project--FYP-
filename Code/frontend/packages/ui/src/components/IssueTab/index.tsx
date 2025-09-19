"use client"

import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm'
import remarkMath from 'remark-math'
import rehypeMathjax from 'rehype-mathjax'

import InstructorDraftExerciseTestCaseList from "@paice/design/components/InstructorDraftExerciseTestCaseList/index"
import Paice from '@paice/services/client';

import useSWR from 'swr';
import { useParams } from 'next/navigation';

import { useState } from 'react'

import { IssuePage, IssueSummary } from "@paice/types/issue";
import { ChevronLeft, ChevronRight } from 'lucide-react';

export default function IssueTab() {
	const params = useParams();
	const semester_id = parseInt(params.semester_id as string);
	const course_id = params.course_id as string;
	const exercise_id = parseInt(params.exercise_id as string);

	const [page, setPage] = useState(1);
	const [reportIdx, setReportIdx] = useState(0);

	const { data, error, isLoading, mutate } = useSWR(
		["Instructor Report List", semester_id, course_id, exercise_id, page],
		([Key, semester_id, course_id, exercise_id, page]: [Key: string, semester_id: number, course_id: string, exercise_id: number, page: number]) => Paice.instructorGetIssueList(semester_id, course_id, exercise_id, page),
		{ suspense: true, fallbackData: Paice.getDummyInstructorIssueList() }
	)

	const getButtonStyles = (value: number) => {
		const unselectedStyles = "flex justify-between text-center shadow-lg items-center m-1 py-2 bg-transparent hover:bg-zinc-100  px-2 rounded-md transition-all duration-150 ease-linear"
		const selectedStyles = "flex justify-between text-center shadow-lg items-center m-1 py-2 bg-blue-100 hover:bg-blue-200  px-2 rounded-md transition-all duration-150 ease-linear"

		if (value === data.issues[reportIdx]?.id) {
			return `${selectedStyles}`;
		}
		else {
			return `${unselectedStyles}`;
		}
	}

	const onResolve = async (issue_id: number) => {
		if (confirm("Are you sure you want to mark this issue as resolved?")) {
			const res = await Paice.instructorResolveIssue(semester_id, course_id, exercise_id, issue_id);
			if (res.ok) {
				mutate(data, { revalidate: true });
			} else {
				alert("Resolve issue failed, status code: " + res.status);
				throw new Error("Resolve issue failed, status code: " + res.status);
			}
		}
	}

	const getIssueDescription = () => {
		return data.issues[reportIdx]?.description || "Please select an issue to view the details.";
	}

	return (
		<div className='flex flex-col grow min-h-0'>
			<div className='flex flex-col h-1/3'>
				<div className="flex flex-row justify-between items-center text-gray-500 mb-2">
					<div className="flex flex-wrap justify-center w-1/4">Name</div>
					<div className="flex flex-wrap justify-center w-1/4">Category</div>
					<div className="flex flex-wrap justify-center w-1/4">Date</div>
					<div className="flex flex-wrap justify-center w-1/4"></div>
				</div>

				<div className='flex flex-col overflow-y-auto'>
					{data.issues.length > 0 && data.issues.map((item: IssueSummary, index: number) => (
						<div key={index} className={getButtonStyles(item.id)}
							onClick={() => { setReportIdx(index) }}
						>
							<div className="w-1/4">{item.reporter}</div>
							<div className="w-1/4">{item.issue_type}</div>
							<div className="w-1/4">{item.report_time}</div>
							<div className="w-1/4">
								<button className="rounded-full shadow border border-gray-400 bg-green-400 hover:bg-green-500 text-sm place-content-center flex grow items-center px-2 py-1 w-full transition-all duration-150 ease-linear"
									onClick={() => { onResolve(item.id) }}
								>
									Mark as Resolved
								</button>

							</div>
						</div>
					))}
					{data.issues.length === 0 && (
						<div className="flex flex-col justify-center items-center w-full h-full">
							<div className="flex flex-col justify-center items-center text-gray-500 px-2">
								No issues available
							</div>
						</div>
					)}
				</div>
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

			{/* the horizontal line act as a separator */}
			<div className="h-px bg-gray-300 my-2"></div>

			<div className="flex flex-row justify-between items-center text-gray-500 mt-2">
				<div className="flex flex-wrap justify-start w-1/3">Issue Details:</div>
			</div>

			<ReactMarkdown
				remarkPlugins={[remarkGfm, remarkMath]}
				rehypePlugins={[rehypeMathjax]}
				className="prose before:prose-code:content-none after:prose-code:content-none rounded-lg shadow border border-gray-400 p-2 grow min-h-0 overflow-y-auto min-w-full"
			>
				{getIssueDescription()}
			</ReactMarkdown>

		</div>
	)
}
