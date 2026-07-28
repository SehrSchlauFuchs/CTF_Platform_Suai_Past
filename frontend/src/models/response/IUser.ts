export type IUser = {
  id: number;
  data: {
    firstname: string;
    secondname: string;
    lastname: string;
    nickname: string;
    team: string;
    team_role: string;
    email: string;
    organization: string;
    avatar_path: string;
    bio: string;
    xp: number;
    ctf_compete: number;
    task_complete: number;
    contact: string;
    is_admin: boolean;
  };
};
