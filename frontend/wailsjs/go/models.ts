export namespace main {
	
	export class TicketDTO {
	    roomId: string;
	    roomTitle: string;
	    expiresAtMs: number;
	    row: number;
	    col: number;
	    purchasedAtMs: number;
	
	    static createFrom(source: any = {}) {
	        return new TicketDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.roomId = source["roomId"];
	        this.roomTitle = source["roomTitle"];
	        this.expiresAtMs = source["expiresAtMs"];
	        this.row = source["row"];
	        this.col = source["col"];
	        this.purchasedAtMs = source["purchasedAtMs"];
	    }
	}
	export class BookSeatResultDTO {
	    status: string;
	    message: string;
	    row: number;
	    col: number;
	    ticket?: TicketDTO;
	
	    static createFrom(source: any = {}) {
	        return new BookSeatResultDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.message = source["message"];
	        this.row = source["row"];
	        this.col = source["col"];
	        this.ticket = this.convertValues(source["ticket"], TicketDTO);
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
	export class CardInput {
	    holder: string;
	    number: string;
	    expiry: string;
	    cvv: string;
	
	    static createFrom(source: any = {}) {
	        return new CardInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.holder = source["holder"];
	        this.number = source["number"];
	        this.expiry = source["expiry"];
	        this.cvv = source["cvv"];
	    }
	}
	export class CreateRoomInput {
	    roomTitle: string;
	    roomDescription: string;
	    rowCount: number;
	    colCount: number;
	    durationMs: number;
	
	    static createFrom(source: any = {}) {
	        return new CreateRoomInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.roomTitle = source["roomTitle"];
	        this.roomDescription = source["roomDescription"];
	        this.rowCount = source["rowCount"];
	        this.colCount = source["colCount"];
	        this.durationMs = source["durationMs"];
	    }
	}
	export class SeatDTO {
	    row: number;
	    col: number;
	
	    static createFrom(source: any = {}) {
	        return new SeatDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.row = source["row"];
	        this.col = source["col"];
	    }
	}
	export class RoomDetailsDTO {
	    roomId: string;
	    roomTitle: string;
	    roomDescription: string;
	    rowCount: number;
	    colCount: number;
	    expiresAtMs: number;
	    bookedSeats: SeatDTO[];
	    streamGen: number;
	
	    static createFrom(source: any = {}) {
	        return new RoomDetailsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.roomId = source["roomId"];
	        this.roomTitle = source["roomTitle"];
	        this.roomDescription = source["roomDescription"];
	        this.rowCount = source["rowCount"];
	        this.colCount = source["colCount"];
	        this.expiresAtMs = source["expiresAtMs"];
	        this.bookedSeats = this.convertValues(source["bookedSeats"], SeatDTO);
	        this.streamGen = source["streamGen"];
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
	export class RoomSummaryDTO {
	    roomId: string;
	    roomTitle: string;
	    roomDescription: string;
	    expiresAtMs: number;
	
	    static createFrom(source: any = {}) {
	        return new RoomSummaryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.roomId = source["roomId"];
	        this.roomTitle = source["roomTitle"];
	        this.roomDescription = source["roomDescription"];
	        this.expiresAtMs = source["expiresAtMs"];
	    }
	}
	
	export class SessionInfo {
	    loggedIn: boolean;
	    userId: number;
	    username: string;
	    isAdmin: boolean;
	    expiresAt: number;
	
	    static createFrom(source: any = {}) {
	        return new SessionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.loggedIn = source["loggedIn"];
	        this.userId = source["userId"];
	        this.username = source["username"];
	        this.isAdmin = source["isAdmin"];
	        this.expiresAt = source["expiresAt"];
	    }
	}

}

