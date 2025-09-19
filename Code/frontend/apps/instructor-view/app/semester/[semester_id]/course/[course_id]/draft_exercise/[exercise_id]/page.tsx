"use client"

import React from 'react'
import ReactMarkdown from 'react-markdown';
import remarkGfm from 'remark-gfm'
import remarkMath from 'remark-math'
import rehypeMathjax from 'rehype-mathjax'

import { useState, SyntheticEvent } from 'react';

import Editor from '@monaco-editor/react';

import { AlignLeft, Lightbulb, MessageSquareWarning, ChartColumnBig, CodeXml, ListChecks, CheckCheck, ListFilter, Pencil } from 'lucide-react';

import { PanelGroup, Panel, PanelResizeHandle } from "react-resizable-panels";

import { Input, Textarea } from '@headlessui/react'

import { ExercisePanel } from '@paice/design/components/ExercisePanel/index'
import InstructorDraftExerciseBar from "@paice/design/components/InstructorDraftExerciseBar/index";

import InstructorDraftExerciseTestCaseList from "@paice/design/components/InstructorDraftExerciseTestCaseList/index"
import Paice from '@paice/services/client';

import useSWR from 'swr';
import { useParams } from 'next/navigation';
import TestCase from '@paice/types/test_case';

import IssueTab from "@paice/design/components/IssueTab/index"

export default function Page() {
	const params = useParams();
	const semester_id = parseInt(params.semester_id as string);
	const course_id = params.course_id as string;
	const exercise_id = parseInt(params.exercise_id as string);

	const { data, error, isLoading, mutate } = useSWR(
		["Instructor exercise", semester_id, course_id, exercise_id],
		(([key, semesterId, courseId, exerciseId]: [key: string, semesterId: number, courseId: string, exerciseId: number]) => Paice.getInstructorExercise(semesterId, courseId, exerciseId)),
		{ suspense: true, fallbackData: Paice.getDummyInstructorExercise(), revalidateOnFocus: false, revalidateOnReconnect: false }
	)

	const currentStage = data.stage

	const [highlightedTab, setHighlightedTab] = useState("description");

	const title = data.title
	const setTitle = (newTitle: string) => mutate({ ...data, title: newTitle }, { revalidate: false })

	const descriptionContent = data.description
	const setDescriptionContent = (newDescription: string) => mutate({ ...data, description: newDescription }, { revalidate: false })
	// const [hintsContent, setHintsContent] = useState("Here are the hints that you may find them useful: \n 1. Could you think of a way to iterate the value from \`1\` to \`(N+M)\`? \n 2. Compute `(N+M)` first maybe useful. \n 3. Using `+=` maybe useful. \n 4. You can **always** assume all inputs are within the *required range*. \n 5. $$ sum = \\frac{(1 + M + N) \\times (M + N)}{2} $$ \n 6. $\\alpha \\theta \\LaTeX$ \n 7. ```console.log('Hi')``` \n 8. $\\colorbox{gray}{\\texttt{print('Hi')}}$");

	const [descriptionUpdate, setDescriptionUpdate] = useState(false);
	// const [hintsUpdate, setHintsUpdate] = useState(false);

	const testCases = data.test_cases
	const setTestCases = (newTestCases: TestCase[]) => {
		mutate({ ...data, test_cases: newTestCases }, { revalidate: false });
	}

	const solution = data.solution || "";
	const setSolution = (newSolution: string) => mutate({ ...data, solution: newSolution }, { revalidate: false })

	const getButtonStyles = (buttonValue: string) => {

		if (currentStage == "draft_round1") {
			if (highlightedTab === buttonValue && highlightedTab === "description") {
				return "mx-2 rounded-t-lg shadow-lg bg-white text-yellow-600 px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab === buttonValue && highlightedTab === "hints") {
				return "mx-2 rounded-t-lg shadow-lg bg-white text-black px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab === buttonValue && highlightedTab === "issues") {
				return "mx-2 rounded-t-lg shadow-lg bg-white text-black px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab !== buttonValue && buttonValue === "description") {
				return "mx-2 rounded-t-lg shadow-lg bg-transparent text-yellow-600/50 px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab !== buttonValue && buttonValue === "issues") {
				return "mx-2 rounded-t-lg shadow-lg bg-transparent text-neutral-300 px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab !== buttonValue && buttonValue === "hints") {
				return "mx-2 rounded-t-lg shadow-lg bg-transparent text-neutral-300 px-2 py-1.5 flex items-center"
			}

			else if (buttonValue === "testcases") {
				return "mx-2 rounded-t-lg shadow-lg bg-white text-yellow-600 px-2 py-1.5 flex items-center"
			}
		}

		if (currentStage == "draft_round2") {
			if (highlightedTab === buttonValue && highlightedTab === "description") {
				return "mx-2 rounded-t-lg shadow-lg bg-white text-black px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab === buttonValue && highlightedTab === "hints") {
				return "mx-2 rounded-t-lg shadow-lg bg-white text-yellow-600 px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab === buttonValue && highlightedTab === "issues") {
				return "mx-2 rounded-t-lg shadow-lg bg-white text-black px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab !== buttonValue && buttonValue === "description") {
				return "mx-2 rounded-t-lg shadow-lg bg-transparent text-neutral-300 px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab !== buttonValue && buttonValue === "issues") {
				return "mx-2 rounded-t-lg shadow-lg bg-transparent text-neutral-300 px-2 py-1.5 flex items-center"
			}

			else if (highlightedTab !== buttonValue && buttonValue === "hints") {
				return "mx-2 rounded-t-lg shadow-lg bg-transparent text-yellow-600/50 px-2 py-1.5 flex items-center"
			}

			else if (buttonValue === "testcases") {
				return "mx-2 rounded-t-lg shadow-lg bg-white text-black px-2 py-1.5 flex items-center"
			}
		}

		else if (currentStage == "unpublished" || currentStage == "published") {
			if (highlightedTab === buttonValue || buttonValue === "testcases") {
				return "mx-2 rounded-t-lg shadow-lg bg-white text-black px-2 py-1.5 flex items-center"
			}
			else {
				return "mx-2 rounded-t-lg shadow-lg bg-transparent text-neutral-300 px-2 py-1.5 flex items-center"
			}

		}

		return "";
	};
	if (error) {
		return <div>Error loading exercise</div>
	}

	return <ExercisePanel
		exerciseBar={<InstructorDraftExerciseBar semester_id={semester_id} course_id={course_id} exercise_id={exercise_id} stage={currentStage!} exercise={data} mutate={mutate} />}
		highlightedTab={highlightedTab}
		setHighlightedTab={setHighlightedTab}
		getButtonStyles={getButtonStyles}
		descriptionPanel={
			<div className="rounded-lg shadow-lg bg-white mb-2 flex border-2 p-4 h-full">
				<PanelGroup direction="horizontal" autoSaveId="markdown">
					{descriptionUpdate &&
						<>
							<Panel className="flex flex-col p-1" order={1} minSize={1} collapsible={true} defaultSize={50} onCollapse={() => { setDescriptionUpdate(false) }}>
								<div className='flex'>
									<div className='ml-2 py-1'>
										Title:
									</div>

									<Input
										type="text"
										placeholder="Title"
										value={title}
										className="border border-gray-400 rounded-lg p-2 w-[95%] h-8 py-2 ml-2"
										onChange={(e: SyntheticEvent) => {
											const target = e.target as HTMLInputElement;
											setTitle(target.value);
										}}
									/>
								</div>
								<Editor
									className="grow shadow-lg m-2 min-w-full"
									defaultLanguage="markdown"
									value={descriptionContent}
									theme="vs"
									options={{ automaticLayout: true, minimap: { enabled: false }, wordWrap: 'on', fontSize: 18 }}
									onChange={(value) => {
										if (typeof value === 'string') {
											setDescriptionContent(value);
										}
									}}
								/>

							</Panel>
							<PanelResizeHandle className="w-1 bg-gray-200 mx-2 hover:bg-gray-400 transition-all duration-150 ease-linear h-full" />
						</>
					}
					<Panel className="flex flex-col min-h-0" order={2} minSize={1} defaultSize={50}>
						<div className='flex justify-between items-start my-4 mx-0'>
							<div className="flex-1 min-w-0">
								<div className="font-bold text-3xl">
									{/* the title of the question */}
									{data.exercise_no}. {title}
								</div>
							</div>

							{!descriptionUpdate && !isLoading && <div className="flex-none w-15">
								<div className="flex flex-wrap h-12">
									<button className="rounded-full shadow border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 place-content-center px-4 my-2 flex items-center" onClick={() => { setDescriptionUpdate(true) }}>
										<Pencil className="mr-2" />
										Edit
									</button>
								</div>
							</div>
							}
						</div>

						<div className='overflow-y-auto h-full'>
							<ReactMarkdown remarkPlugins={[remarkGfm, remarkMath]} rehypePlugins={[rehypeMathjax]} className="prose before:prose-code:content-none after:prose-code:content-none min-w-full">
								{descriptionContent}
							</ReactMarkdown>
						</div>
					</Panel>
				</PanelGroup>
			</div>
		}

		issuePanel={
			<div className="rounded-lg shadow-lg bg-white mb-2 flex flex-col border-2 p-4 h-full">
				<IssueTab />
			</div>
		}

		// hintPanel={currentStage == Stage.firstDraft ? <div className="rounded-lg shadow-lg bg-neutral-200 mb-2 flex flex-col p-4 flex-grow justify-center items-center h-full">

		// 	<div className="items-center text-neutral-400">Hints not available in current stage of review.</div>
		// 	<div className="items-center text-neutral-400">It will be provided in the next stage of review.</div>

		// </div> : <div className="rounded-lg shadow-lg bg-white mb-2 flex flex-col border-2 p-4 h-full overflow-y-auto">
		// 	<PanelGroup direction="horizontal" autoSaveId="markdown">
		// 		{hintsUpdate &&
		// 			<>
		// 				<Panel className="p-1" order={1} minSize={1} collapsible={true} onCollapse={() => { setHintsUpdate(false) }}>
		// 					<Editor
		// 						className="grow shadow-lg m-2 min-w-full"
		// 						defaultLanguage="markdown"
		// 						value={hintsContent}
		// 						theme="vs-dark"
		// 						options={{ automaticLayout: true, minimap: { enabled: false }, wordWrap: 'on' }}
		// 						onChange={(value) => {
		// 							if (typeof value === 'string') {
		// 								setHintsContent(value);
		// 							}
		// 						}}
		// 					/>
		// 				</Panel>
		// 				<PanelResizeHandle className="w-1 bg-gray-200 mx-2 hover:bg-gray-400 transition-all duration-150 ease-linear h-full" />
		// 			</>
		// 		}
		// 		<Panel className="flex flex-col min-h-0" order={2} minSize={1}>
		// 			<div className='flex justify-between items-start my-4 mx-0'>
		// 				<div className="flex-1 min-w-0">
		// 					<div className="font-bold text-3xl">
		// 						{/* the title of the question */}
		// 						Hints
		// 					</div>
		// 				</div>

		// 				{!hintsUpdate && <div className="flex-none w-15">
		// 					<div className="flex flex-wrap h-12">
		// 						<button className="rounded-full shadow border border-gray-400 bg-fuchsia-300/30 hover:bg-fuchsia-400/30 place-content-center px-4 my-2 flex items-center" onClick={() => { setHintsUpdate(true) }}>
		// 							<Pencil className="mr-2" />
		// 							Edit
		// 						</button>
		// 					</div>
		// 				</div>
		// 				}
		// 			</div>

		// 			<div className='overflow-y-auto h-full'>
		// 				<ReactMarkdown remarkPlugins={[remarkGfm, remarkMath]} rehypePlugins={[rehypeMathjax]} className="prose before:prose-code:content-none after:prose-code:content-none min-w-full">
		// 					{hintsContent}
		// 				</ReactMarkdown>
		// 			</div>
		// 		</Panel>
		// 	</PanelGroup>
		// </div>}

		codeTab={
			<div className='flex flex-col p-4 h-full'>
				<div className="flex flex-none">

					{currentStage == "draft_round1" &&
						<button disabled className="mx-2 rounded-t-lg shadow-lg bg-neutral-200 px-2 py-1.5 flex items-center text-neutral-400"><CodeXml className="mr-1" />Solution</button>
					}

					{currentStage == "draft_round2" &&
						<button className="mx-2 rounded-t-lg shadow-lg bg-white px-2 py-1.5 flex items-center text-yellow-600"><CodeXml className="mr-1" />Solution</button>
					}

					{(currentStage == "unpublished" || currentStage == "published") &&
						<button className="mx-2 rounded-t-lg shadow-lg bg-white px-2 py-1.5 flex items-center text-black"><CodeXml className="mr-1" />Solution</button>
					}

				</div>
				<div className="grow flex flex-col min-h-0">

					{currentStage == "draft_round1" &&
						<div className="rounded-lg shadow-lg bg-neutral-200 mb-2 flex flex-col p-4 flex-grow justify-center items-center h-full overflow-y-auto">
							<div className="items-center text-neutral-400">Solution not available in current stage of review.</div>
							<div className="items-center text-neutral-400">It will be provided in the next stage of review.</div>
						</div>
					}

					{(currentStage == "draft_round2" || currentStage == "unpublished" || currentStage == "published") &&
						<div className="rounded-lg shadow-lg bg-white mb-2 flex flex-col border-2 p-4 flex-grow h-full overflow-y-auto">
							<Editor
								className="grow shadow-lg"
								defaultLanguage="python"
								value={solution}
								theme="vs"
								options={{ automaticLayout: true, minimap: { enabled: false }, fontSize: 18 }}
								onChange={(value) => {
									if (typeof value === 'string') {
										setSolution(value);
									}
								}}
							/>
						</div>
					}

				</div>
			</div >
		}
		testcaseList={< InstructorDraftExerciseTestCaseList testCases={testCases} setTestCases={setTestCases} isLoading={isLoading} />}
	/>
}