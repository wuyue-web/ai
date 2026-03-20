export namespace models {
	
	export class TaskOptions {
	    max_concurrent: number;
	    interval: number;
	    captcha_enabled: boolean;
	    smart_delay: boolean;
	    stop_on_success: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TaskOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.max_concurrent = source["max_concurrent"];
	        this.interval = source["interval"];
	        this.captcha_enabled = source["captcha_enabled"];
	        this.smart_delay = source["smart_delay"];
	        this.stop_on_success = source["stop_on_success"];
	    }
	}
	export class BruteTask {
	    id: string;
	    name: string;
	    target_id: string;
	    target_url: string;
	    mode: string;
	    status: string;
	    progress: number;
	    current_idx: number;
	    total_count: number;
	    success_count: number;
	    failed_count: number;
	    username: string;
	    password: string;
	    options: TaskOptions;
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    started_at: any;
	    // Go type: time
	    finished_at: any;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new BruteTask(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.target_id = source["target_id"];
	        this.target_url = source["target_url"];
	        this.mode = source["mode"];
	        this.status = source["status"];
	        this.progress = source["progress"];
	        this.current_idx = source["current_idx"];
	        this.total_count = source["total_count"];
	        this.success_count = source["success_count"];
	        this.failed_count = source["failed_count"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.options = this.convertValues(source["options"], TaskOptions);
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.started_at = this.convertValues(source["started_at"], null);
	        this.finished_at = this.convertValues(source["finished_at"], null);
	        this.error = source["error"];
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
	export class CreateTaskRequest {
	    name: string;
	    target_id: string;
	    target_url: string;
	    auth_type: string;
	    verify_url: string;
	    mode: string;
	    username: string;
	    password: string;
	    username_dict: string;
	    password_dict: string;
	    headers: Record<string, string>;
	    proxy: string;
	    options: TaskOptions;
	
	    static createFrom(source: any = {}) {
	        return new CreateTaskRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.target_id = source["target_id"];
	        this.target_url = source["target_url"];
	        this.auth_type = source["auth_type"];
	        this.verify_url = source["verify_url"];
	        this.mode = source["mode"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.username_dict = source["username_dict"];
	        this.password_dict = source["password_dict"];
	        this.headers = source["headers"];
	        this.proxy = source["proxy"];
	        this.options = this.convertValues(source["options"], TaskOptions);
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
	export class Result {
	    task_id: string;
	    target_url: string;
	    username: string;
	    password: string;
	    status: string;
	    reason: string;
	    duration: number;
	    // Go type: time
	    timestamp: any;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.task_id = source["task_id"];
	        this.target_url = source["target_url"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.status = source["status"];
	        this.reason = source["reason"];
	        this.duration = source["duration"];
	        this.timestamp = this.convertValues(source["timestamp"], null);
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
	export class Target {
	    id: string;
	    name: string;
	    url: string;
	    auth_type: string;
	    group: string;
	    verify_url: string;
	    headers: Record<string, string>;
	    proxy: string;
	    // Go type: time
	    created_at: any;
	    // Go type: time
	    updated_at: any;
	
	    static createFrom(source: any = {}) {
	        return new Target(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.auth_type = source["auth_type"];
	        this.group = source["group"];
	        this.verify_url = source["verify_url"];
	        this.headers = source["headers"];
	        this.proxy = source["proxy"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.updated_at = this.convertValues(source["updated_at"], null);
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

