"use client";
import Header from "@paice/design/components/Header/index";
import Paice from "@paice/services/client";

export default function View({ children }: { children: React.ReactNode }) {
	return (<>
		<Header getBasicInfo={Paice.getInstructorBasicInfo} background_color={"bg-white"} />
		{children}
	</>)
}