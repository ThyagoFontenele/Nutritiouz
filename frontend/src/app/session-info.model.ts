import { User } from './shared/user.model';

export interface SessionInfo {
  data: {
    user: User;
    today: Date;
  };
}
