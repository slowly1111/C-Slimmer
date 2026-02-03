export namespace cleaner {
	
	export class CleanResult {
	    totalCleaned: number;
	    totalSkipped: number;
	    filesCleaned: number;
	    filesSkipped: number;
	    cleanTime: number;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new CleanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalCleaned = source["totalCleaned"];
	        this.totalSkipped = source["totalSkipped"];
	        this.filesCleaned = source["filesCleaned"];
	        this.filesSkipped = source["filesSkipped"];
	        this.cleanTime = source["cleanTime"];
	        this.errors = source["errors"];
	    }
	}

}

export namespace scanner {
	
	export class ScanItem {
	    id: string;
	    name: string;
	    description: string;
	    path: string;
	    size: number;
	    count: number;
	    category: string;
	    selected: boolean;
	    safe: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ScanItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.count = source["count"];
	        this.category = source["category"];
	        this.selected = source["selected"];
	        this.safe = source["safe"];
	    }
	}
	export class ScanResult {
	    items: ScanItem[];
	    totalSize: number;
	    totalCount: number;
	    scanTime: number;
	
	    static createFrom(source: any = {}) {
	        return new ScanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], ScanItem);
	        this.totalSize = source["totalSize"];
	        this.totalCount = source["totalCount"];
	        this.scanTime = source["scanTime"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

