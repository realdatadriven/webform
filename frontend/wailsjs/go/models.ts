export namespace data {
	
	export class Field {
	    id: number;
	    entityId: number;
	    name: string;
	    label: string;
	    fieldType: string;
	    required: boolean;
	    unique: boolean;
	    defaultValue?: string;
	    position: number;
	
	    static createFrom(source: any = {}) {
	        return new Field(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.entityId = source["entityId"];
	        this.name = source["name"];
	        this.label = source["label"];
	        this.fieldType = source["fieldType"];
	        this.required = source["required"];
	        this.unique = source["unique"];
	        this.defaultValue = source["defaultValue"];
	        this.position = source["position"];
	    }
	}
	export class Entity {
	    id: number;
	    name: string;
	    singularName?: string;
	    tableName: string;
	    description?: string;
	    active: boolean;
	    fields?: Field[];
	
	    static createFrom(source: any = {}) {
	        return new Entity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.singularName = source["singularName"];
	        this.tableName = source["tableName"];
	        this.description = source["description"];
	        this.active = source["active"];
	        this.fields = this.convertValues(source["fields"], Field);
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

