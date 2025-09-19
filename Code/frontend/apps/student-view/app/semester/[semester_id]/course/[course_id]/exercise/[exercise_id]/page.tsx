"use client";

// for rendering markdown in description and hints
import React, { useEffect } from 'react'
import ReactMarkdown from 'react-markdown'; // Import react-markdown
import remarkGfm from 'remark-gfm'
import remarkMath from 'remark-math'
import rehypeMathjax from 'rehype-mathjax'
// import { Prism as SyntaxHighlighter } from 'react-syntax-highlighter';
// import { solarizedlight } from 'react-syntax-highlighter/dist/esm/styles/prism';

// for the icons
import { CodeXml, Flag, Check, X, ClipboardPenLine } from 'lucide-react';

// for the tabs on left side
import { useState } from 'react';

import { Description, Dialog, DialogPanel, DialogTitle, Textarea } from '@headlessui/react'

import Editor from '@monaco-editor/react';

import TestCaseList from "@paice/design/components/TestCaseList/index";

import SubmissionList from "@paice/design/components/SubmissionLIst/index";
import { ExercisePanel } from "@paice/design/components/ExercisePanel/index";

// the top bar of initial exercise page
import InitialExerciseBar from "@paice/design/components/InitialExerciseBar/index";
import { useParams } from 'next/navigation';
import useSWR from 'swr';
import Paice from '@paice/services/client';
import TestCase from '@paice/types/test_case';

import { ReportIssues, ReportIssueType } from "@paice/types/report_issues"
import { Panel, PanelGroup, PanelResizeHandle } from 'react-resizable-panels';

export default function Page() {
	const params = useParams();
	const course_id = params.course_id as string;
	const exercise_id = parseInt(params.exercise_id as string);
	const semester_id = parseInt(params.semester_id as string);

	const { data, error, isLoading, mutate } = useSWR(
		["Student exercise", semester_id, course_id, exercise_id],
		([key, semester, courseId, exerciseId]: [key: string, semester: number, courseId: string, exerciseId: number]) => Paice.getStudentExercise(semester, courseId, exerciseId),
		{ suspense: true, fallbackData: Paice.getDummyStudentExercise(), revalidateOnFocus: false, revalidateOnReconnect: false }
	)

	const testCases = useSWR(
		["Student test cases", semester_id, course_id, exercise_id],
		([key, semester, courseId, exerciseId]: [key: string, semester: number, courseId: string, exerciseId: number]) => Paice.getStudentExercise(semester, courseId, exerciseId),
		{ suspense: true, fallbackData: Paice.getDummyStudentExercise(), revalidateOnFocus: false, revalidateOnReconnect: false }
	)

	const [highlightedTab, setHighlightedTab] = useState("description");

	const title = data.title
	const descriptionContent = data.description

	// tracking whether the report button is being clicked or not
	const isReported = data.issue_reported_by_user;
	const setIsReported = (value: boolean) => {
		mutate({ ...data, issue_reported_by_user: value });
	}

	// whether to show the report issue popup window
	const [showReportWindowValue, setShowReportWindowValue] = useState(false);
	const [code, setCode] = useState("# Code here");

	// const setReportCount = (value: number) => {
	// 	mutate({ ...data, issue_count: value });
	// }
	const [reportContent, setReportContent] = useState("");

	const handleReportClick = () => {
		// setIsReported(!isReported);
		handleShowReportWindow();
	};

	// show report window
	const handleShowReportWindow = () => {
		setShowReportWindowValue(true);
	}

	// close report window
	const handleSubmitReportWindow = async () => {
		const res = await Paice.studentReportIssue(semester_id, course_id, exercise_id, {
			description: reportContent,
			issue_type_id: selectedError,
		})
		if (res.ok) {
			alert("Report submitted successfully");
			setIsReported(true);
			setSelectedError(ReportIssueType.INAPPROPRIATE_QUESTION);
			setReportContent("");
			setShowReportWindowValue(false);
		} else {
			alert("Failed to submit report, status code: " + res.status);
			throw new Error("Failed to submit report, status code: " + res.status);
		}
	}

	const getButtonStyles = (buttonValue: string) => {
		if (buttonValue === "testcases") return "mx-2 rounded-t-lg shadow-lg bg-white text-black px-2 py-1.5 flex items-center";
		return highlightedTab === buttonValue
			? "mx-2 rounded-t-lg shadow-lg bg-white text-[#000000] px-2 py-1.5 flex items-center"
			: "mx-2 rounded-t-lg shadow-lg bg-[#f6f8fa] text-[#cccccc] px-2 py-1.5 flex items-center";
	};

	// below are for the report issue pop up modal window
	// ----- START -----

	// close report window (for cancel button in report issue popup window)
	const handleCancelReportWindow = () => {
		setShowReportWindowValue(false);
	}

	const handleErrorButtonClick = (label: ReportIssueType) => {
		setSelectedError(label);
	};

	// which error(s) issue has been selected
	const [selectedError, setSelectedError] = useState(ReportIssueType.INAPPROPRIATE_QUESTION);

	const errorButtonLabels = [
		"Inappropriate Question",
		"Wrong Question",
		"Incorrect Test Cases",
		"Incorrect Sample Solution",
		"Others",
	];

	// ----- END -----

	const [selectedSubmission, setSelectedSubmission] = useState(0);

	const submissionData = useSWR(
		["Student submission", semester_id, course_id, exercise_id, selectedSubmission < data.submissions.length ? data.submissions[selectedSubmission]!.submission_id : 0],
		data.submissions.length > 0 ? ([key, semester, courseId, exerciseId, submissionId]: [key: string, semester: number, courseId: string, exerciseId: number, submissionId: number]) => Paice.getStudentSubmission(semester, courseId, exerciseId, submissionId) : null,
		{ suspense: true, fallbackData: Paice.getDummyStudentSubmission() }
	)

	const submissionCode = submissionData.data.code || Paice.getDummyStudentSubmission().code;

	const [graderTaskId, setGraderTaskId] = useState("");
	const [mode, setMode] = useState("test");

	const graderResults = useSWR(
		["Student grader results", semester_id, course_id, exercise_id, graderTaskId],
		(graderTaskId !== "" ? ([key, semester, courseId, exerciseId, taskId]: [key: string, semester: number, courseId: string, exerciseId: number, taskId: string]) => Paice.studentGetGradingResult(semester, courseId, exerciseId, taskId) : null),
		{
			suspense: true,
			fallbackData: null,
		}
	)

	useEffect(() => {
		if (graderTaskId !== "" && graderResults.data) {
			const newTestCases = testCases.data.test_cases.map((testCase) => {
				if (mode === "test" && testCase.visibility === "hidden") {
					return testCase;
				}
				const result = graderResults.data!.find((result) => result.id === testCase.id);
				if (result) {
					return result;
				}
				return testCase;
			});
			setGraderTaskId("");
			testCases.mutate({ ...testCases.data, test_cases: newTestCases }, { revalidate: false });
			mutate(data, { revalidate: true });
		}
	}, [graderTaskId, graderResults.data, data.test_cases, mode, mutate]);

	return <ExercisePanel
		exerciseBar={<InitialExerciseBar semester_id={semester_id} course_id={course_id} exercise_id={exercise_id} code={code} graderTaskId={graderTaskId} setGraderTaskId={setGraderTaskId} setMode={setMode} testCases={testCases} />}
		highlightedTab={highlightedTab}
		setHighlightedTab={setHighlightedTab}
		getButtonStyles={getButtonStyles}
		descriptionPanel={
			<div className="rounded-lg shadow-lg bg-white mb-2 flex flex-col border-2 p-4 h-full">
				<div className='flex justify-between items-start my-4 mx-0'>
					<div className="flex-1 min-w-0">
						<div className="font-bold text-3xl">
							{/* the title of the question */}
							{data.exercise_no}. {title}
						</div>
					</div>
					<div className="flex-none w-15">
						{/* the report button */}

						{/* ----- MODAL START ----- */}
						<button
							className={`flex flex-row justify-center items-center rounded-full h-8 border-gray-400 shadow border-2 ${isReported ? 'bg-red-200 hover:bg-red-300' : 'bg-white hover:bg-gray-200'} place-content-center px-4 my-2`}
							onClick={handleReportClick}
						>
							<Flag className="mr-1" />
							{"Report" + " | " + data.issue_count}
						</button>

						{/* the pop up modal report window */}
						<>
							<Dialog open={showReportWindowValue} onClose={handleCancelReportWindow} className="relative z-50">
								<div className="fixed inset-0 bg-gray-800 bg-opacity-50 flex items-center justify-center p-4">
									<DialogPanel className="max-w-5xl space-y-4 border-0 bg-white p-12 rounded-lg border-gray-400">
										<DialogTitle className="font-bold">Report Issue</DialogTitle>

										<Description>What kind of error did you encounter?</Description>

										<div className="grid grid-cols-2 gap-2">
											{errorButtonLabels.map((label: string, index: number) => (
												<button
													key={label}
													onClick={() => handleErrorButtonClick(index + 1)}
													className={`grow mx-2 my-1 rounded-full px-4 py-2 ${selectedError === (index + 1) ? 'bg-[#cce8ff] text-[#0d99ff] hover:bg-[#70bfff]/[0.5] border border-[#0d99ff] shadow-inner' : 'bg-zinc-200 text-zinc-600 hover:bg-zinc-300 border border-gray-400 shadow-md'}`}
												>
													{label}
												</button>
											))}
										</div>

										<Description>Description:</Description>

										<Textarea
											className="mt-3 shadow block w-full resize-none rounded-lg border border-gray-400 bg-white py-1.5 px-3 text-sm text-black focus:outline-none focus:ring-2 focus:ring-[#cce8ff]"
											rows={5}
											value={reportContent}
											onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) => setReportContent(e.target.value)}
										/>

										<div className="flex gap-4 justify-evenly">
											<button onClick={handleCancelReportWindow} className="h-8 flex flex-row justify-center items-center rounded-full border border-gray-400 bg-gray-400/50 hover:bg-gray-500/50 place-content-center px-4 my-2">
												<X className="mr-1" />
												Cancel
											</button>
											<button onClick={handleSubmitReportWindow} className="h-8 flex flex-row justify-center items-center rounded-full border border-gray-400 bg-lime-400/50 hover:bg-lime-500/50 place-content-center px-4 my-2">
												<Check className="mr-1" />
												Submit
											</button>
										</div>
									</DialogPanel>
								</div>
							</Dialog>
						</>

						{/* ----- MODAL END ----- */}

					</div>
				</div>

				{/* the question description */}

				<div className='grow overflow-y-auto'>
					<ReactMarkdown remarkPlugins={[remarkGfm, remarkMath]} rehypePlugins={[rehypeMathjax]} className="prose before:prose-code:content-none after:prose-code:content-none min-w-full">
						{descriptionContent}
					</ReactMarkdown>
				</div>
			</div>
		}
		submissionPanel={
			<div className="rounded-lg shadow-lg bg-white mb-2 flex flex-col border-2 p-4 grow min-h-0">
				<PanelGroup direction="vertical" className="grow min-h-0 flex flex-col">
					<Panel minSize={10} defaultSize={33} order={1} collapsible={false} className='w-full overflow-y-auto min-h-0 grow flex'>
						{/* the submission history */}
						<SubmissionList submissions={data.submissions} selectedSubmission={selectedSubmission} setSelectedSubmission={setSelectedSubmission} />
					</Panel>

					{/* the corresponding code of the selected submission */}
					{data.submissions.length > 0 && <>
						<PanelResizeHandle className="h-1 bg-gray-300 hover:bg-gray-500 transition-all duration-150 ease-linear w-full" />
						<Panel minSize={10} defaultSize={67} order={2} collapsible={false} className='w-full my-4 flex flex-col min-h-0 grow'>
							<Editor
								className="min-h-0 grow overflow-y-auto shadow-md"
								defaultLanguage="python"
								value={submissionCode}
								theme="vs"
								options={{ readOnly: true, minimap: { enabled: false }, automaticLayout: true, fontSize: 18 }}
							/>
						</Panel>
					</>}
				</PanelGroup>
				{data.submissions.length > 0 &&
					<div className='flex justify-end min-h-0'>
						<button className="flex flex-row justify-center items-center rounded-full border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 place-content-center px-4 py-1 shadow" onClick={
							() => {
								window.location.href = `/semester/${semester_id}/course/${course_id}/exercise/${exercise_id}/result/${data.submissions[selectedSubmission]!.submission_id}`;
							}
						}><ClipboardPenLine className="mr-1" />View report of this submission</button>
					</div>
				}
			</div>
		}
		// hintPanel={
		// 	<div className="rounded-lg shadow-lg bg-white mb-2 flex flex-col border-2 p-4 h-full overflow-y-auto">
		// 		<ReactMarkdown remarkPlugins={[remarkGfm, remarkMath]} rehypePlugins={[rehypeMathjax]} className="prose before:prose-code:content-none after:prose-code:content-none min-w-full">
		// 			{hintsContent}
		// 		</ReactMarkdown>
		// 	</div>
		// }
		codeTab={
			<div className='flex flex-col p-4 h-full'>
				<div className="flex flex-none">
					<button className="mx-2 rounded-t-lg shadow-lg bg-white px-2 py-1.5 flex items-center"><CodeXml className="mr-1" /> Coding Area</button>
				</div>
				<div className="rounded-lg shadow-lg bg-white mb-2 flex flex-col border-2 p-4 flex-grow h-full overflow-y-auto">
					<Editor
						className="grow shadow-lg"
						defaultLanguage="python"
						value={code}
						theme="vs"
						options={{ automaticLayout: true, minimap: { enabled: false }, fontSize: 18 }}
						onChange={(value) => {
							if (typeof value === 'string') {
								setCode(value);
							}
						}}
					/>
				</div>
			</div>
		}
		testcaseList={<TestCaseList testCases={testCases.data.test_cases} />}
	/>;
}