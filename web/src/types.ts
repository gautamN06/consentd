export interface DecideRequest {
    user_id: string;
    region: string;
    data_category: string;
    purpose: string;
}

export interface TraceStep {
    rule_id?: string;
    matched: boolean;
    note: string;
}

export interface DecideResponse {
    allowed: boolean;
    reason: string;
    trace: TraceStep[];
}

export interface ConsentRequest {
    user_id: string;
    purpose: string;
    granted: boolean; 
}

export interface DecisionRecord {
    id: number;
    user_id: string;
    request: DecideRequest;
    allowed: boolean;
    reason: string;
    trace: TraceStep[];
    decided_at: string; 
}


