"use client"

import { Menu, Bell, Settings, CircleUserRound, CircleHelp, ArrowLeftToLine } from 'lucide-react';
import { useState, useRef, useEffect } from 'react';

import Paice from '@paice/services/client';
import useSWR from 'swr';
import { useParams } from 'next/navigation';
import { CourseSummary } from '@paice/types/course';
import { BasicInfo } from '@paice/types/user_info';

export default function Header({ getBasicInfo, background_color }: { getBasicInfo: (semester: number) => Promise<BasicInfo>, background_color: string }) {
	const [isSideBarOpen, setIsSideBarOpen] = useState(false);
	const sidebarRef = useRef<HTMLDivElement>(null);
	const menuButtonRef = useRef<HTMLButtonElement>(null);

	const toggleSideBar = () => setIsSideBarOpen(!isSideBarOpen);

	useEffect(() => {
		const handleClickOutside = (event: MouseEvent) => {
			if (!sidebarRef.current?.contains(event.target as Node) &&
				!menuButtonRef.current?.contains(event.target as Node)) {
				setIsSideBarOpen(false);
			}
		};

		if (isSideBarOpen) {
			document.addEventListener('click', handleClickOutside);
		}
		return () => document.removeEventListener('click', handleClickOutside);
	}, [isSideBarOpen]);


	const params = useParams();
	const semester = parseInt(params.semester_id as string);

	const { data, error, isLoading, mutate } = useSWR(
		["Basic info", semester],
		([key, semester]: [key: string, semester: number]) => getBasicInfo(semester),
		{ suspense: true, fallbackData: Paice.getDummyBasicInfo() }
	)

	const courses: CourseSummary[] = data.courses;

	return (
		<>
			<div className={`w-full h-12 ${background_color} flex justify-between items-center border-b-2 border-[#D0D7DE] flex-none`}>
				<div className="flex flex-none">
					<button
						ref={menuButtonRef}
						onClick={toggleSideBar}
						className="w-6 h-6 mx-2"
					>
						<Menu className="stroke-[#7f7f7f]" />
					</button>
					<a href="/" className="w-6 h-6 mx-2">
						<img
							src="/paice-logo.svg"
							alt="PAiCE"
							className="w-6 h-6"
						/>
					</a>
				</div>
				<div className="flex flex-none pr-4">
					{data.user.name}
					{/* <button className="w-6 h-6 mx-2">
						<CircleHelp className="stroke-[#7f7f7f]" />
					</button>
					<button className="w-6 h-6 mx-2">
						<Settings className="stroke-[#7f7f7f]" />
					</button>
					<button className="w-6 h-6 mx-2">
						<CircleUserRound className="stroke-[#7f7f7f]" />
					</button> */}
				</div>
			</div>

			{/* Sidebar */}
			<div
				ref={sidebarRef}
				className={`fixed left-0 top-12 h-[calc(100vh-3rem)] w-64 bg-white 
				transform transition-transform duration-300 border-r-2 border-slate-300
				${isSideBarOpen ? 'translate-x-0' : '-translate-x-full'}`}
			>
				{/* Sidebar content */}
				<div className="flex flex-col">
					<button
						onClick={toggleSideBar}
						className="p-1 flex flex-row justify-end items-center text-gray-500">
						<ArrowLeftToLine className="scale-110" />
					</button>
					<div className="text-xl font-semibold text-gray-500 flex flex-row justify-center items-center">Courses</div>
					<div className="py-6 flex flex-col mt-4 space-y-3 items-center">
						{
							courses.map((course: CourseSummary, index: number) => (
								<button key={index} className="flex flex-row text-lg font-medium justify-center items-center" onClick={
									() => {
										if (!isLoading)
											window.location.href = `/semester/${semester}/course/${course.id}`;
									}
								}>{course.course_code}</button>
							))
						}
					</div>
				</div>
			</div>
		</>
	);
}