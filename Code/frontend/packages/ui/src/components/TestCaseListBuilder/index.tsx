import { Panel, PanelGroup, PanelResizeHandle } from "react-resizable-panels";

export default function TestCaseListBuilder({
	testCaseList,
	testCase
}: {
	testCaseList: React.ReactNode,
	testCase: React.ReactNode
}) {
	return <PanelGroup autoSaveId="test-case-list" direction="horizontal">
		<Panel className="h-full" minSize={5} defaultSize={20}>
			<div className="h-full overflow-y-auto">
				{testCaseList}
			</div>
		</Panel>
		<PanelResizeHandle className="w-1 bg-gray-300 hover:bg-gray-500 transition-all duration-150 ease-linear h-full" />
		<Panel minSize={5} defaultSize={80}>
			<div className="h-full overflow-y-auto">
				{testCase}
			</div>
		</Panel>
	</PanelGroup>
}