import { Nutritionist } from './nutritionist/nutritionist';
import { User } from './user/user';

export interface SessionInfo {
  user?: User;
  nutritionist?: Nutritionist;
  role?: 'user' | 'nutritionist';
  today: Date;
}
