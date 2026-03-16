export interface SecurityQuestion {
  id: number;
  question: string;
}

export interface SecurityQuestionResponse {
  message: string;
  data: SecurityQuestion[];
}
