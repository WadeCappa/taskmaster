create database taskmaster_db;

\c taskmaster_db
create sequence task_ids start 101;
create table tasks (
	task_id           bigint primary key default nextval('task_ids'),
	user_id           bigint not null,
	parent_task_id    bigint references tasks(task_id) on delete cascade,
	title             text not null,
	description       text not null default '',
	status            smallint not null default 0,  -- 0=open, 1=in_progress, 2=closed
	-- priority scale is intentionally unlabeled here; see README for the semantics
	-- of each value (0=most urgent .. 3=least urgent)
	priority          smallint not null default 2 check (priority between 0 and 3),
	cost_minutes      integer not null default 1 check (cost_minutes > 0),
	deadline          timestamptz,
	created_time      timestamptz not null default now()
);
create index status_task_lookup on tasks (user_id, status);
create index task_by_parent on tasks (parent_task_id);

create table task_blocked_by (
	task_id     bigint not null references tasks(task_id) on delete cascade,
	blocked_by  bigint not null references tasks(task_id) on delete cascade,
	primary key (task_id, blocked_by)
);
create index task_blocked_by_blocker on task_blocked_by (blocked_by);

create sequence category_ids start 101;
create table categories (
	category_id   bigint primary key default nextval('category_ids'),
	user_id       bigint not null,
	name          text not null,
	created_time  timestamptz not null default now(),
	unique (user_id, name)
);
create index category_by_user on categories (user_id);

create table task_categories (
	task_id      bigint not null references tasks(task_id) on delete cascade,
	category_id  bigint not null references categories(category_id) on delete cascade,
	primary key (task_id, category_id)
);
create index task_categories_by_category on task_categories (category_id);

create sequence addendum_ids start 101;
create table addendums (
	addendum_id  bigint primary key default nextval('addendum_ids'),
	user_id      bigint not null,
	task_id      bigint not null references tasks(task_id) on delete cascade,
	content      text not null,
	created_time timestamptz not null default now()
);
create index addendum_by_task on addendums (task_id, created_time);

-- The nil task
insert into tasks (task_id, user_Id, parent_task_id, title, description, status, created_time) values (0,0,0,'','',0,now());
