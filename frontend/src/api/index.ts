import $api from "@/http";

export type NewsItem = {
  id: number;
  data: {
    title: string;
    text: string;
    image?: string | "";
    created_at: string;
    status: "past" | "upcoming";
  };
};

export type Competition = {
  id: number;
  data: {
    name: string;
    description: string;
    start_at: string;
    end_at: string;
    member_count: number;
    image_path: string;
    status: string;
    port?: number;
    mode?: string;
  };
};

export async function getTeam(teamId: number) {
  const response = await $api.get(`/team?team_id=${teamId}`);
  return response.data;
}

export async function getUser(userId: number) {
  const response = await $api.get(`/user?user_id=${userId}`);
  return response.data;
}

export async function getNews(): Promise<NewsItem[]> {
  const response = await $api.get("/news");
  return response.data;
}

export async function getCompetitions(): Promise<Competition[]> {
  const response = await $api.get("/events");
  return response.data;
}

export type CompetitionDetailResponse = {
  id: number;
  data: {
    name: string;
    description: string;
    start_at: string;
    end_at: string;
    member_count: number;
    image_path: string;
    status: string;
    created_by: number;
    created_at: string;
    port?: number;
    mode?: string;
  };
  user_registration: {
    is_registered: boolean;
    team_id: number;
    team_name: string;
    invite_code: string;
  };
};

export async function getCompetitionDetail(id: number): Promise<CompetitionDetailResponse> {
  const response = await $api.get(`/events/${id}`);
  return response.data;
}

export type EventTeamInfo = {
  id: number;
  teamname: string;
  teamlead_id: number;
  invite_code: string;
  members_count: number;
};

export async function getEventTeams(eventId: number): Promise<EventTeamInfo[]> {
  const response = await $api.get(`/events/${eventId}/teams`);
  return response.data;
}

export async function createEventTeam(eventId: number, teamname: string) {
  const response = await $api.post(`/events/${eventId}/teams`, { teamname });
  return response.data;
}

export async function joinEventTeam(eventId: number, inviteCode: string) {
  const response = await $api.post(`/events/${eventId}/teams/join`, { invite_code: inviteCode });
  return response.data;
}

export type UserListItem = {
  id: number;
  nickname: string;
  firstname: string;
  secondname: string;
  lastname: string;
  xp: number;
  ctf_compete: number;
  task_complete: number;
  avatar_path: string;
  bio: string;
};

export async function getUsers(sortBy: string = "xp", query: string = ""): Promise<UserListItem[]> {
  const response = await $api.get(`/users?sort_by=${sortBy}&query=${query}`);
  return response.data;
}

export type CreateCompetitionPayload = {
  name: string;
  description: string;
  start_at: string;
  end_at: string;
  members_count: number;
  image_path?: string;
  status?: string;
  mode?: string;
};

export async function createCompetition(payload: CreateCompetitionPayload) {
  const response = await $api.post("/events", payload);
  return response.data;
}

export async function updateCompetition(eventId: number, payload: Partial<CreateCompetitionPayload>) {
  const response = await $api.put(`/events/${eventId}`, payload);
  return response.data;
}

