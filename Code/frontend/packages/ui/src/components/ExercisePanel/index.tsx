"use client";
import { Button } from "@headlessui/react";
import { AlignLeft, Clock, CodeXml, Lightbulb, ListChecks, MessageSquareWarning } from "lucide-react";
import { JSX } from "react";
import { Panel, PanelGroup, PanelResizeHandle } from "react-resizable-panels";
import Editor from '@monaco-editor/react';

export function ExercisePanel({
	exerciseBar,
	highlightedTab,
	setHighlightedTab,
	getButtonStyles,
	descriptionPanel,
	submissionPanel,
	hintPanel,
	issuePanel,
	codeTab,
	testcaseList,
}: {
	exerciseBar: React.ReactNode,
	highlightedTab: string,
	setHighlightedTab: (tab: string) => void,
	getButtonStyles: (tab: string) => string,
	descriptionPanel?: React.ReactNode,
	submissionPanel?: React.ReactNode,
	hintPanel?: React.ReactNode,
	issuePanel?: React.ReactNode,
	codeTab: React.ReactNode,
	testcaseList: React.ReactNode,
}) {
	return (
		<>
			{/* the top bar of initial exercise page */}
			<div>
				{exerciseBar}
			</div>
			<PanelGroup autoSaveId="description-solution" direction="horizontal">
				<Panel className="h-full" minSize={10} defaultSize={50} collapsible={true} collapsedSize={1}>
					<div className='flex flex-col h-full p-4'>
						<div className="flex flex-none">
							{/* change the appearance of the tab is selected */}
							{descriptionPanel && <button className={getButtonStyles("description")} onClick={() => { setHighlightedTab("description") }}><AlignLeft className="mr-1" /> Description</button>}
							{submissionPanel && <button className={getButtonStyles("submissions")} onClick={() => { setHighlightedTab("submissions") }}><Clock className="mr-1" />Submissions</button>}
							{/* {hintPanel && <button className={getButtonStyles("hints")} onClick={() => { setHighlightedTab("hints") }}><Lightbulb className="mr-1" />Hints</button>} */}
							{issuePanel && <button className={getButtonStyles("issues")} onClick={() => { setHighlightedTab("issues") }}><MessageSquareWarning className="mr-1" />Issues</button>}
						</div>
						<div className="grow flex flex-col min-h-0">
							{(highlightedTab == "description") && descriptionPanel}
							{(highlightedTab == "submissions") && submissionPanel}
							{/* {(highlightedTab == "hints") && hintPanel} */}
							{(highlightedTab == "issues") && issuePanel}
						</div>
					</div>
				</Panel>
				<PanelResizeHandle className="w-1 bg-gray-300 hover:bg-gray-500 transition-all duration-150 ease-linear h-full" />
				<Panel minSize={10} defaultSize={50} collapsible={true} collapsedSize={1}>
					<PanelGroup autoSaveId="solution-testcase" direction="vertical">
						<Panel minSize={10} collapsible={true} collapsedSize={2} defaultSize={50}>
							{codeTab}
						</Panel>
						<PanelResizeHandle className="h-1 bg-gray-300 hover:bg-gray-500 transition-all duration-150 ease-linear w-full" />
						<Panel minSize={10} collapsible={true} collapsedSize={2} defaultSize={50}>
							<div className="flex flex-col p-4 flex-none h-full">
								<div className="flex flex-none">
									<button className={getButtonStyles("testcases")}><ListChecks className="mr-1" /> Test Cases</button>
								</div>
								<div className="grow min-h-0 rounded-lg shadow-lg bg-white mb-2 flex flex-col border-2 p-4">
									{testcaseList}
								</div>
							</div>
						</Panel>
					</PanelGroup>
				</Panel>
			</PanelGroup>

		</>
	)
}