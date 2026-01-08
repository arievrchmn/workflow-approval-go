-- Workflows table
CREATE TABLE IF NOT EXISTS workflows (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Workflow steps table
CREATE TABLE IF NOT EXISTS workflow_steps (
    id UUID PRIMARY KEY,
    workflow_id UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    level INT NOT NULL,
    actor VARCHAR(255) NOT NULL,
    conditions JSONB DEFAULT '{}',
    CONSTRAINT unique_workflow_step_level UNIQUE (workflow_id, level)
);

-- Requests table
CREATE TABLE IF NOT EXISTS requests (
    id UUID PRIMARY KEY,
    workflow_id UUID NOT NULL REFERENCES workflows(id),
    current_step INT NOT NULL DEFAULT 1,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    amount BIGINT NOT NULL,
    version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Approval history table
CREATE TABLE IF NOT EXISTS approval_history (
    id UUID PRIMARY KEY,
    request_id UUID NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    step_level INT NOT NULL,
    action VARCHAR(50) NOT NULL,
    actor_id UUID NOT NULL,
    comment TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_workflow_steps_workflow_id ON workflow_steps(workflow_id);
CREATE INDEX idx_workflow_steps_workflow_level ON workflow_steps(workflow_id, level);
CREATE INDEX idx_requests_workflow_id ON requests(workflow_id);
CREATE INDEX idx_requests_status ON requests(status);
CREATE INDEX idx_requests_workflow_status ON requests(workflow_id, status);
CREATE INDEX idx_approval_history_request_id ON approval_history(request_id);