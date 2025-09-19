import { useEffect } from "react";
import { redirect, useRouter } from "next/navigation";
import Paice from "@paice/services/client";

export default function LoginPage() {
	const url = Paice.loginUrl();
	redirect(url);
}