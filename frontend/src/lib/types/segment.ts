// Segment-typer basert på API_DESIGN.md

export type SegmentType = 'all' | 'company' | 'role' | 'custom';

export interface Segment {
  id: string;
  type: SegmentType;
  companyId?: string;
  role?: string;
  name: string;
}
