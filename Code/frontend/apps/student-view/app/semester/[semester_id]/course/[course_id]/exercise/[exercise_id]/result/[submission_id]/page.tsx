"use client";

import Paice from "@paice/services/client";
import { AlignLeft, ChevronLeft, Clock, Lightbulb, ListChecks, NotebookPen } from "lucide-react";
import { useParams } from "next/navigation";
import { useState } from "react";
import remarkGfm from "remark-gfm";
import remarkMath from "remark-math";
import useSWR from "swr";
import { PanelGroup, Panel, PanelResizeHandle } from "react-resizable-panels";

import React from 'react'
import ReactMarkdown from 'react-markdown'; // Import react-markdown
import rehypeMathjax from 'rehype-mathjax'
// import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';
// import { solarizedlight } from 'react-syntax-highlighter/dist/esm/styles/prism';

// for the icons
import { CodeXml, Flag, Check, X } from 'lucide-react';

import { Description, Dialog, DialogPanel, DialogTitle, Textarea } from '@headlessui/react'

import Editor from '@monaco-editor/react';

import TestCaseList from "@paice/design/components/TestCaseList/index";

import SubmissionList from "@paice/design/components/SubmissionLIst/index";
import { ExercisePanel } from "@paice/design/components/ExercisePanel/index";

// the top bar of initial exercise page
import InitialExerciseBar from "@paice/design/components/InitialExerciseBar/index";
import TestCase from '@paice/types/test_case';

import { ReportIssues, ReportIssueType } from "@paice/types/report_issues"
import { SubmissionDetail } from "@paice/types/submission";


export default function Page() {
	const [highlightedTab, setHighlightedTab] = useState("description");
	const params = useParams();

	const semester_id = parseInt(params.semester_id as string);
	const course_id = params.course_id as string;
	const exercise_id = parseInt(params.exercise_id as string);
	const submission_id = parseInt(params.submission_id as string);

	const [needFetch, setNeedFetch] = useState(true);

	const submission = useSWR<SubmissionDetail | null>(
		["Student exercise result with id", semester_id, course_id, exercise_id, submission_id],
		submission_id > 0 ? ([key, semester_id, course_id, exercise_id, submission_id]: [key: string, semester_id: number, course_id: string, exercise_id: number, submission_id: number]) =>
			Paice.getStudentSubmissionDetails(semester_id, course_id, exercise_id, submission_id) : null,
		{
			suspense: true,
			fallbackData: Paice.getDummyStudentExerciseResult(),
		}
	)

	const exercise = useSWR(
		["Student exercise", semester_id, course_id, exercise_id],
		([key, semester_id, course_id, exercise_id]: [key: string, semester_id: number, course_id: string, exercise_id: number]) =>
			Paice.getStudentExercise(semester_id, course_id, exercise_id),
		{
			suspense: true,
			fallbackData: Paice.getDummyStudentExercise(),
		}
	)

	const styleSuggestion = useSWR(
		["Student style suggestion", semester_id, course_id, exercise_id, submission_id],
		(needFetch && submission.data ? (([key, semester_id, course_id, exercise_id, submission_id]: [key: string, semester_id: number, course_id: string, exercise_id: number, submission_id: number]) =>
			Paice.getStudentStyleSuggestion(semester_id, course_id, exercise_id, submission_id)) : null),
		{
			suspense: true,
			fallbackData: Paice.getDummyStudentStyleSuggestion(),
			refreshInterval: 3000,
		}
	)

	if (needFetch && styleSuggestion.data !== Paice.getDummyStudentStyleSuggestion()) {
		setNeedFetch(false);
	}

	const getButtonStyles = (buttonValue: string) => {
		if (highlightedTab === buttonValue) {
			return "mx-2 rounded-t-lg shadow-lg bg-white text-black px-2 py-1.5 flex items-center"
		}
		else {
			return "mx-2 rounded-t-lg shadow-lg bg-transparent text-neutral-300 px-2 py-1.5 flex items-center"
		}
	}
	return (
		<div className="flex flex-col w-11/12 grow self-center min-h-0">
			<div>
				<button className="flex flex-row text-base items-center text-black hover:text-gray-400" onClick={() => {
					window.location.href = `/semester/${semester_id}/course/${course_id}/exercise/${exercise_id}`;
				}}><ChevronLeft className="color-black" />Back</button>
			</div>
			<div className="font-bold text-3xl my-2">
				{exercise.data.exercise_no}. {exercise.data.title}
			</div>
			<div className='flex flex-col grow min-h-0 p-4'>
				<div className="flex flex-none min-h-0">
					{/* change the appearance of the tab is selected */}
					<button className={getButtonStyles("description")} onClick={() => { setHighlightedTab("description") }}><AlignLeft className="mr-1" /> Description</button>
					<button className={getButtonStyles("test_cases")} onClick={() => { setHighlightedTab("test_cases") }}><ListChecks className="mr-1" />Test Cases</button>
					<button className={getButtonStyles("solution")} onClick={() => { setHighlightedTab("solution") }}><Lightbulb className="mr-1" />Sample Solution</button>
					<button className={getButtonStyles("style")} onClick={() => { setHighlightedTab("style") }}><NotebookPen className="mr-1" />Style Suggestion</button>
				</div>
				<div className="grow flex flex-col min-h-0 rounded-lg shadow-lg bg-white mb-2 border-2 p-4 overflow-y-auto">
					{highlightedTab === "description" &&
						<ReactMarkdown remarkPlugins={[remarkGfm, remarkMath]} rehypePlugins={[rehypeMathjax]} className="prose before:prose-code:content-none after:prose-code:content-none min-w-full min-h-0 grow">
							{exercise.data.description}
						</ReactMarkdown>}
					{highlightedTab === "test_cases" &&
						<TestCaseList testCases={submission.data?.results ? submission.data.results : exercise.data.test_cases} />
					}
					{highlightedTab === "solution" &&
						(
							<div className='w-full h-full'>
								<Editor
									className="h-full overflow-y-auto shadow-md"
									defaultLanguage="python"
									value={exercise.data.solution}
									theme="light"
									options={{ readOnly: true, minimap: { enabled: false }, automaticLayout: true, fontSize: 18 }}
								/>
							</div>
						)
					}
					{highlightedTab === "style" &&
						(
							<PanelGroup direction="horizontal" autoSaveId="style">
								<Panel minSize={10} defaultSize={50} collapsible={false}>
									<div className='w-full h-full flex flex-col'>
										<div className="text-2xl font-bold mb-2">
											Your Code
										</div>
										<Editor
											className="h-full overflow-y-auto shadow-md mr-1"
											defaultLanguage="python"
											value={submission.data?.code ? submission.data!.code : "No submitted code"}
											theme="light"
											options={{ readOnly: true, minimap: { enabled: false }, automaticLayout: true, fontSize: 18 }}
										/>
									</div>
								</Panel>
								<PanelResizeHandle className="w-1 bg-gray-300 hover:bg-gray-500 transition-all duration-150 ease-linear h-full" />
								<Panel minSize={10} defaultSize={50} collapsible={false}>
									<div className='w-full h-full flex flex-col mx-4'>
										<div className="text-2xl font-bold mb-2">
											Style Suggestion
										</div>
										{submission.data?.code ?
											<ReactMarkdown remarkPlugins={[remarkGfm, remarkMath]} rehypePlugins={[rehypeMathjax]} className="prose before:prose-code:content-none after:prose-code:content-none pr-4 overflow-y-auto min-h-0 grow min-w-full">
												{styleSuggestion.data}
											</ReactMarkdown>
											: "No submitted code"
										}
									</div>
								</Panel>
							</PanelGroup>
						)}
				</div>
			</div>
		</div>
	)
}