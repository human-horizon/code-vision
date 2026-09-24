export interface Parameter {
    Name: string
    Type: string
}

export interface ParsedSignature {
    Name: string
    Params: Parameter[]
    Returns: string[]
}

export interface Export {
    Name: string
    Kind: string
    Line: number
    StartLine: number
    EndLine: number
    Signature: string
    ParsedSignature?: ParsedSignature
    Doc: string
    Source: string
}

export interface Import {
    From: string
    To: string
    Kind: string
    Line: number
}

export interface FileInfo {
    path: string
    name: string
    lang: string
    size: number
    loc: number
    complexity: number
    exportCount: number
}

export interface TreeNode {
    name: string
    path: string
    isDir: boolean
    children?: TreeNode[]
}

export interface FileDetail {
    path: string
    name: string
    lang: string
    size: number
    loc: number
    metrics: {
        LOC: number
        Complexity: number
        ImportCount: number
        ExportCount: number
        CommentLOC: number
    }
    exports: Export[]
    imports: Import[]
}

export interface Project {
    name: string
    root: string
    languages: Record<string, number>
    metrics: {
        totalFiles: number
        totalLOC: number
        totalModules: number
        mainLanguage: string
    }
}

export interface GraphNode {
    id: string
    label: string
    type: string
}

export interface GraphEdge {
    from: string
    to: string
    kind: string
    label: string
}

export interface GraphData {
    nodes: GraphNode[]
    edges: GraphEdge[]
}

export interface Hotspot {
    path: string
    score: number
}

export interface MetricsData {
    totalFiles: number
    totalLOC: number
    totalImports: number
    maxDepth: number
    cyclomaticAvg: number
    hotspots: Hotspot[]
}
