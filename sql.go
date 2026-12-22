package uls

type tableInfo struct {
	CreateTableDDL string
	Indexes        []string
}

var TableData = map[string]tableInfo{
	"AD": {
		CreateTableDDL: `
(
    record_type               	    TEXT NOT NULL,
    unique_system_identifier  	    INTEGER NOT NULL,
    uls_file_number           	    TEXT,
    ebf_number                	    TEXT,
    application_purpose       	    TEXT,
    application_status       		TEXT,
    application_fee_exempt    	    TEXT,
    regulatory_fee_exempt     	    TEXT,
    source                    	    TEXT,
    requested_expiration_date_mmdd 	TEXT,
    receipt_date              	    TEXT,
    notification_code         	    TEXT,
    notification_date         	    TEXT,
    expanding_area_or_contour 	    TEXT,
    change_type               	    TEXT,
    original_application_purpose 	TEXT,
    requesting_a_waiver       	    TEXT,
    how_many_waivers_requested 	    INTEGER,
    any_attachments           	    TEXT,
    number_of_requested_sids  	    INTEGER,
    fee_control_num           	    TEXT,
    date_entered              	    TEXT,
    reason                    	    TEXT,
    frequency_coordination_indicat 	TEXT,
    emergency_sta             	    TEXT,
    overall_change_type       	    TEXT,
    slow_growth_ind           	    TEXT,
    previous_waiver           	    TEXT,
    waiver_deferral_fee       	    TEXT,
    has_term_pending_ind		    TEXT,
    use_of_service       		    TEXT
)`,
		Indexes: []string{"unique_system_identifier"},
	},
	"AM": {
		CreateTableDDL: `
(
    record_type               	TEXT NOT NULL,
    unique_system_identifier  	INTEGER NOT NULL,
    uls_file_num              	TEXT,
    ebf_number                	TEXT,
    callsign                  	TEXT,
    operator_class            	TEXT,
    group_code                	TEXT,
    region_code               	INTEGER,
    trustee_callsign          	TEXT,
    trustee_indicator         	TEXT,
    physician_certification   	TEXT,
    ve_signature              	TEXT,
    systematic_callsign_change 	TEXT,
    vanity_callsign_change    	TEXT,
    vanity_relationship       	TEXT,
    previous_callsign         	TEXT,
    previous_operator_class   	TEXT,
    trustee_name              	TEXT
)`,
		Indexes: []string{"unique_system_identifier", "callsign"},
	},
	"AT": {
		CreateTableDDL: `
(
    record_type                 TEXT,
    unique_system_identifier    INTEGER NOT NULL,
    uls_file_number             TEXT,
    ebf_number                  TEXT,
    attachment_code             TEXT,
    attachment_description      TEXT,
    attachment_date             TEXT,
    attachment_file_name        TEXT,
    attachment_action_performed TEXT
)`,
		Indexes: []string{"unique_system_identifier"},
	},

	"CO": {
		CreateTableDDL: `
(
    record_type               TEXT NOT NULL,
    unique_system_identifier  INTEGER NOT NULL,
    uls_file_num              TEXT,
    callsign                  TEXT,
    comment_date              TEXT,
    description               TEXT,
    status_code				  TEXT,
    status_date				  TEXT
)`,
		Indexes: []string{"unique_system_identifier", "callsign"},
	},

	"EN": {
		CreateTableDDL: `
(
    record_type               TEXT NOT NULL,
    unique_system_identifier  INTEGER NOT NULL,
    uls_file_number           TEXT,
    ebf_number                TEXT,
    call_sign                 TEXT,
    entity_type               TEXT,
    licensee_id               TEXT,
    entity_name               TEXT,
    first_name                TEXT,
    mi                        TEXT,
    last_name                 TEXT,
    suffix                    TEXT,
    phone                     TEXT,
    fax                       TEXT,
    email                     TEXT,
    street_address            TEXT,
    city                      TEXT,
    state                     TEXT,
    zip_code                  TEXT,
    po_box                    TEXT,
    attention_line            TEXT,
    sgin                      TEXT,
    frn                       TEXT,
    applicant_type_code       TEXT,
    applicant_type_other      TEXT,
    status_code               TEXT,
    status_date               TEXT,
    lic_category_code         TEXT,
    linked_license_id         INTEGER,
    linked_callsign           TEXT
)`,
		Indexes: []string{"unique_system_identifier", "call_sign", "entity_name"},
	},

	"HD": {
		CreateTableDDL: `
(
    record_type               		TEXT NOT NULL,
    unique_system_identifier  		INTEGER NOT NULL,
    uls_file_number           		TEXT,
    ebf_number                		TEXT,
    call_sign                 		TEXT,
    license_status            		TEXT,
    radio_service_code        		TEXT,
    grant_date                		TEXT,
    expired_date              		TEXT,
    cancellation_date         		TEXT,
    eligibility_rule_num      		TEXT,
    applicant_type_code_reserved	TEXT,
    alien                     		TEXT,
    alien_government          		TEXT,
    alien_corporation         		TEXT,
    alien_officer             		TEXT,
    alien_control             		TEXT,
    revoked                   		TEXT,
    convicted                 		TEXT,
    adjudged                  		TEXT,
    involved_reserved      			TEXT,
    common_carrier            		TEXT,
    non_common_carrier        		TEXT,
    private_comm              		TEXT,
    fixed                     		TEXT,
    mobile                    		TEXT,
    radiolocation             		TEXT,
    satellite                 		TEXT,
    developmental_or_sta      		TEXT,
    interconnected_service    		TEXT,
    certifier_first_name      		TEXT,
    certifier_mi              		TEXT,
    certifier_last_name       		TEXT,
    certifier_suffix          		TEXT,
    certifier_title           		TEXT,
    sex                       		TEXT,
    african_american          		TEXT,
    native_american           		TEXT,
    hawaiian                  		TEXT,
    asian                     		TEXT,
    white                     		TEXT,
    ethnicity                 		TEXT,
    effective_date            		TEXT,
    last_action_date          		TEXT,
    auction_id                		INTEGER,
    reg_stat_broad_serv       		TEXT,
    band_manager              		TEXT,
    type_serv_broad_serv      		TEXT,
    alien_ruling              		TEXT,
    licensee_name_change			TEXT,
    whitespace_ind            		TEXT,
    additional_cert_choice    		TEXT,
    additional_cert_answer    		TEXT,
    discontinuation_ind       		TEXT,
    regulatory_compliance_ind 		TEXT,
    eligibility_cert_900        	TEXT,
    transition_plan_cert_900    	TEXT,
    return_spectrum_cert_900  		TEXT,
    payment_cert_900        		TEXT
		)`,
		Indexes: []string{"unique_system_identifier", "call_sign", "grant_date", "expired_date", "license_status"},
	},

	"HS": {
		CreateTableDDL: `
(
    record_type               TEXT NOT NULL,
    unique_system_identifier  INTEGER,
    uls_file_number           TEXT,
    callsign                  TEXT,
    log_date                  TEXT,
    code                      TEXT
)`,
		Indexes: []string{"unique_system_identifier", "callsign"},
	},

	"LA": {
		CreateTableDDL: `
(
    record_type               TEXT NOT NULL,
    unique_system_identifier  INTEGER NOT NULL,
    callsign                  TEXT,
    attachment_code           TEXT,
    attachment_desc           TEXT,
    attachment_date           TEXT,
    attachment_filename       TEXT,
    action_performed          TEXT
)`,
		Indexes: []string{"unique_system_identifier", "callsign"},
	},

	"SC": {
		CreateTableDDL: `
(
    record_type                 TEXT NOT NULL,
    unique_system_identifier    INTEGER NOT NULL,
    uls_file_number             TEXT,
    ebf_number                  TEXT,
    callsign                    TEXT,
    special_condition_type      TEXT,
    special_condition_code      INTEGER,
	status_code		            TEXT,
	status_date		            TEXT
		)`,
		Indexes: []string{"unique_system_identifier", "callsign"},
	},

	"SF": {
		CreateTableDDL: `
(
    record_type                 TEXT,
    unique_system_identifier    INTEGER NOT NULL,
    uls_file_number             TEXT,
    ebf_number                  TEXT,
    callsign                    TEXT,
    lic_freeform_cond_type      TEXT,
    unique_lic_freeform_id      INTEGER,
    sequence_number             INTEGER,
    lic_freeform_condition      TEXT,
	status_code		            TEXT,
	status_date		            TEXT
)`,
		Indexes: []string{"unique_system_identifier", "callsign"},
	},
	"VC": {
		CreateTableDDL: `
(
    record_type               TEXT NOT NULL,
    unique_system_identifier  INTEGER NOT NULL,
    uls_file_number           TEXT,
    ebf_number                TEXT,
    request_sequence          INTEGER,
    callsign_requested        TEXT,
)`,
		Indexes: []string{"unique_system_identifier", "callsign_requested"},
	},
}
