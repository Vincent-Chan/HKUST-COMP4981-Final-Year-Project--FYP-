SET check_function_bodies = false;
CREATE FUNCTION public.set_current_timestamp_updated_at() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
  _new record;
BEGIN
  _new := NEW;
  _new."updated_at" = NOW();
  RETURN _new;
END;
$$;
CREATE TABLE public.course (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    course_code text NOT NULL,
    name text NOT NULL,
    language_id integer NOT NULL,
    semester integer NOT NULL
);
CREATE SEQUENCE public.course_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.course_id_seq OWNED BY public.course.id;
CREATE TABLE public.exercise (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    status text NOT NULL,
    name text NOT NULL,
    question_no integer NOT NULL,
    difficulty text
);
CREATE TABLE public.exercise_difficulty (
    difficulty text NOT NULL
);
CREATE SEQUENCE public.exercise_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.exercise_id_seq OWNED BY public.exercise.id;
CREATE TABLE public.exercise_status (
    status text NOT NULL
);
CREATE TABLE public.exercise_topic_relation (
    exercise_id integer NOT NULL,
    topic_id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE TABLE public.issue (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id integer NOT NULL,
    exercise_id integer NOT NULL,
    issue_type_id integer NOT NULL
);
CREATE SEQUENCE public.issue_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.issue_id_seq OWNED BY public.issue.id;
CREATE TABLE public.issue_type (
    id integer NOT NULL,
    description text NOT NULL
);
CREATE SEQUENCE public.issue_type_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.issue_type_id_seq OWNED BY public.issue_type.id;
CREATE TABLE public.language (
    id integer NOT NULL,
    name text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE SEQUENCE public.language_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.language_id_seq OWNED BY public.language.id;
CREATE TABLE public.major (
    name text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE TABLE public.role (
    role text NOT NULL
);
CREATE TABLE public.solve_status (
    status text NOT NULL
);
CREATE TABLE public.submission (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id integer NOT NULL,
    exercise_id integer NOT NULL,
    status text NOT NULL
);
CREATE SEQUENCE public.submission_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.submission_id_seq OWNED BY public.submission.id;
CREATE TABLE public.submission_status (
    status text NOT NULL
);
CREATE TABLE public.test_case (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    exercise_id integer NOT NULL,
    visibility text NOT NULL
);
CREATE SEQUENCE public.test_case_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.test_case_id_seq OWNED BY public.test_case.id;
CREATE TABLE public.topic (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    name text NOT NULL,
    week_id integer NOT NULL,
    "order" integer NOT NULL
);
CREATE SEQUENCE public.topic_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.topic_id_seq OWNED BY public.topic.id;
CREATE TABLE public."user" (
    id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    name text NOT NULL,
    email text NOT NULL
);
CREATE TABLE public.user_course_relation (
    user_id integer NOT NULL,
    course_id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    role text NOT NULL
);
CREATE TABLE public.user_exercise_relation (
    user_id integer NOT NULL,
    exercise_id integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    status text NOT NULL
);
CREATE SEQUENCE public.user_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.user_id_seq OWNED BY public."user".id;
CREATE TABLE public.user_major_relation (
    user_id integer NOT NULL,
    major_name text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE TABLE public.user_topic_relation (
    user_id integer NOT NULL,
    topic_id integer NOT NULL,
    last_attempt timestamp with time zone DEFAULT now() NOT NULL
);
CREATE TABLE public.visibility (
    visibility text NOT NULL
);
CREATE TABLE public.week (
    id integer NOT NULL,
    course_id integer NOT NULL,
    week_no integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE SEQUENCE public.week_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.week_id_seq OWNED BY public.week.id;
ALTER TABLE ONLY public.course ALTER COLUMN id SET DEFAULT nextval('public.course_id_seq'::regclass);
ALTER TABLE ONLY public.exercise ALTER COLUMN id SET DEFAULT nextval('public.exercise_id_seq'::regclass);
ALTER TABLE ONLY public.issue ALTER COLUMN id SET DEFAULT nextval('public.issue_id_seq'::regclass);
ALTER TABLE ONLY public.issue_type ALTER COLUMN id SET DEFAULT nextval('public.issue_type_id_seq'::regclass);
ALTER TABLE ONLY public.language ALTER COLUMN id SET DEFAULT nextval('public.language_id_seq'::regclass);
ALTER TABLE ONLY public.submission ALTER COLUMN id SET DEFAULT nextval('public.submission_id_seq'::regclass);
ALTER TABLE ONLY public.test_case ALTER COLUMN id SET DEFAULT nextval('public.test_case_id_seq'::regclass);
ALTER TABLE ONLY public.topic ALTER COLUMN id SET DEFAULT nextval('public.topic_id_seq'::regclass);
ALTER TABLE ONLY public."user" ALTER COLUMN id SET DEFAULT nextval('public.user_id_seq'::regclass);
ALTER TABLE ONLY public.week ALTER COLUMN id SET DEFAULT nextval('public.week_id_seq'::regclass);
ALTER TABLE ONLY public.course
    ADD CONSTRAINT course_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.exercise_difficulty
    ADD CONSTRAINT exercise_difficulty_pkey PRIMARY KEY (difficulty);
ALTER TABLE ONLY public.exercise
    ADD CONSTRAINT exercise_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.exercise_status
    ADD CONSTRAINT exercise_status_pkey PRIMARY KEY (status);
ALTER TABLE ONLY public.exercise_topic_relation
    ADD CONSTRAINT exercise_topic_relation_pkey PRIMARY KEY (exercise_id, topic_id);
ALTER TABLE ONLY public.issue
    ADD CONSTRAINT issue_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.issue_type
    ADD CONSTRAINT issue_type_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.language
    ADD CONSTRAINT language_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.major
    ADD CONSTRAINT major_pkey PRIMARY KEY (name);
ALTER TABLE ONLY public.role
    ADD CONSTRAINT role_pkey PRIMARY KEY (role);
ALTER TABLE ONLY public.solve_status
    ADD CONSTRAINT solve_status_pkey PRIMARY KEY (status);
ALTER TABLE ONLY public.submission
    ADD CONSTRAINT submission_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.submission_status
    ADD CONSTRAINT submission_status_pkey PRIMARY KEY (status);
ALTER TABLE ONLY public.test_case
    ADD CONSTRAINT test_case_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.visibility
    ADD CONSTRAINT test_case_visibility_pkey PRIMARY KEY (visibility);
ALTER TABLE ONLY public.topic
    ADD CONSTRAINT topic_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.user_course_relation
    ADD CONSTRAINT user_course_relation_pkey PRIMARY KEY (user_id, course_id);
ALTER TABLE ONLY public.user_exercise_relation
    ADD CONSTRAINT user_exercise_relation_pkey PRIMARY KEY (user_id, exercise_id);
ALTER TABLE ONLY public.user_major_relation
    ADD CONSTRAINT user_major_relation_pkey PRIMARY KEY (user_id, major_name);
ALTER TABLE ONLY public."user"
    ADD CONSTRAINT user_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.user_topic_relation
    ADD CONSTRAINT user_topic_relation_pkey PRIMARY KEY (user_id, topic_id);
ALTER TABLE ONLY public.week
    ADD CONSTRAINT week_pkey PRIMARY KEY (id);
CREATE TRIGGER set_public_course_updated_at BEFORE UPDATE ON public.course FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_course_updated_at ON public.course IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_exercise_topic_relation_updated_at BEFORE UPDATE ON public.exercise_topic_relation FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_exercise_topic_relation_updated_at ON public.exercise_topic_relation IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_exercise_updated_at BEFORE UPDATE ON public.exercise FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_exercise_updated_at ON public.exercise IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_issue_type_updated_at BEFORE UPDATE ON public.issue_type FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_issue_type_updated_at ON public.issue_type IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_issue_updated_at BEFORE UPDATE ON public.issue FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_issue_updated_at ON public.issue IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_language_updated_at BEFORE UPDATE ON public.language FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_language_updated_at ON public.language IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_major_updated_at BEFORE UPDATE ON public.major FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_major_updated_at ON public.major IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_submission_updated_at BEFORE UPDATE ON public.submission FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_submission_updated_at ON public.submission IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_test_case_updated_at BEFORE UPDATE ON public.test_case FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_test_case_updated_at ON public.test_case IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_topic_updated_at BEFORE UPDATE ON public.topic FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_topic_updated_at ON public.topic IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_user_course_relation_updated_at BEFORE UPDATE ON public.user_course_relation FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_user_course_relation_updated_at ON public.user_course_relation IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_user_exercise_relation_updated_at BEFORE UPDATE ON public.user_exercise_relation FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_user_exercise_relation_updated_at ON public.user_exercise_relation IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_user_major_relation_updated_at BEFORE UPDATE ON public.user_major_relation FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_user_major_relation_updated_at ON public.user_major_relation IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_user_updated_at BEFORE UPDATE ON public."user" FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_user_updated_at ON public."user" IS 'trigger to set value of column "updated_at" to current timestamp on row update';
CREATE TRIGGER set_public_week_updated_at BEFORE UPDATE ON public.week FOR EACH ROW EXECUTE FUNCTION public.set_current_timestamp_updated_at();
COMMENT ON TRIGGER set_public_week_updated_at ON public.week IS 'trigger to set value of column "updated_at" to current timestamp on row update';
ALTER TABLE ONLY public.course
    ADD CONSTRAINT course_language_id_fkey FOREIGN KEY (language_id) REFERENCES public.language(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.exercise
    ADD CONSTRAINT exercise_status_fkey FOREIGN KEY (status) REFERENCES public.exercise_status(status) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.exercise_topic_relation
    ADD CONSTRAINT exercise_topic_relation_exercise_id_fkey FOREIGN KEY (exercise_id) REFERENCES public.exercise(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.exercise_topic_relation
    ADD CONSTRAINT exercise_topic_relation_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.issue
    ADD CONSTRAINT issue_exercise_id_fkey FOREIGN KEY (exercise_id) REFERENCES public.exercise(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.issue
    ADD CONSTRAINT issue_issue_type_id_fkey FOREIGN KEY (issue_type_id) REFERENCES public.issue_type(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.issue
    ADD CONSTRAINT issue_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.submission
    ADD CONSTRAINT submission_exercise_id_fkey FOREIGN KEY (exercise_id) REFERENCES public.exercise(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.submission
    ADD CONSTRAINT submission_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.test_case
    ADD CONSTRAINT test_case_exercise_id_fkey FOREIGN KEY (exercise_id) REFERENCES public.exercise(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.test_case
    ADD CONSTRAINT test_case_visibility_fkey FOREIGN KEY (visibility) REFERENCES public.visibility(visibility) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.topic
    ADD CONSTRAINT topic_week_id_fkey FOREIGN KEY (week_id) REFERENCES public.week(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_course_relation
    ADD CONSTRAINT user_course_relation_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.course(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_course_relation
    ADD CONSTRAINT user_course_relation_role_fkey FOREIGN KEY (role) REFERENCES public.role(role) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_course_relation
    ADD CONSTRAINT user_course_relation_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_exercise_relation
    ADD CONSTRAINT user_exercise_relation_exercise_id_fkey FOREIGN KEY (exercise_id) REFERENCES public.exercise(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_exercise_relation
    ADD CONSTRAINT user_exercise_relation_status_fkey FOREIGN KEY (status) REFERENCES public.solve_status(status) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_exercise_relation
    ADD CONSTRAINT user_exercise_relation_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_major_relation
    ADD CONSTRAINT user_major_relation_major_fkey FOREIGN KEY (major_name) REFERENCES public.major(name) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_major_relation
    ADD CONSTRAINT user_major_relation_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_topic_relation
    ADD CONSTRAINT user_topic_relation_topic_id_fkey FOREIGN KEY (topic_id) REFERENCES public.topic(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.user_topic_relation
    ADD CONSTRAINT user_topic_relation_user_id_fkey FOREIGN KEY (user_id) REFERENCES public."user"(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
ALTER TABLE ONLY public.week
    ADD CONSTRAINT week_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.course(id) ON UPDATE RESTRICT ON DELETE RESTRICT;
