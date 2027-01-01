import copy

VERSION = "19.2.6202275"
DAY = "2027-01-01"

VERSIONS = {
    "result": 0,
    "data": {
        "list": [
            {"version_id": "19.2.6202275", "start_time": "2020010112", "end_time": "2099123123"},
            {"version_id": "19.2.6179554", "start_time": "2019120115", "end_time": "2099123123"},
        ]
    },
}

OVERVIEW = {
    "result": 0,
    "data": [
        {
            "avg_level": "8.614",
            "avg_rank": "4.282",
            "level_dist": '["8,103588","9,154290"]',
            "rank_dist": '["1,50569","2,47943"]',
            "top1_cnt": "50569",
            "top4_cnt": "190247",
            "total_games": "350535",
        }
    ],
}

LINEUP_RANK = {
    "result": 0,
    "data": [
        {
            "id": "winlineup_AAAA",
            "lineup_tag": "8级D牌",
            "avg_rank": "2.669",
            "avg_rank_delta": "-1.445",
            "comp_rate": "0.005",
            "comp_s": "1809",
            "lineup": {
                "traits": [
                    {"trait_id": "DA_Arcanist19", "chess_num": "2"},
                    {"trait_id": "DA_Frontman19", "chess_num": "2"},
                ],
                "main_c_chess_id": "DA_Jhin19",
                "chess_ids": ["DA_Galio19", "DA_Jhin19"],
                "emblems": [],
            },
            "champion_content_id_num": ["100593", "100602"],
            "main_traits": [{"trait_id": "DA_Jazz19", "chess_num": "3"}],
            "main_traits_num": [{"trait_id": "10560", "chess_num": "4"}],
            "minor_traits": [{"trait_id": "DA_Arcanist19", "chess_num": "2"}],
            "minor_traits_num": [{"trait_id": "10516", "chess_num": "2"}, {"trait_id": "10529", "chess_num": "1"}],
            "assist_chess_id": "DA_Vladimir19",
            "second_assist_chess_id": "DA_Thresh19",
            "mc_champion_id_num": "100602",
            "main_c_chess_equip": ["DA_Deathblade", "DA_InfinityEdge"],
            "assist_chess_equip": ["DA_BlueBuff"],
            "second_assist_chess_equip": ["DA_Crownguard"],
            "top1_cnt": "428",
            "top4_cnt": "1613",
            "total": "350535",
            "final_level": "9",
            "score": 3.32083339266643,
            "tier": "A",
        }
    ],
}

HERO_RANK = {
    "result": 0,
    "data": [
        {
            "avg_rank": "4.064",
            "avg_rank_delta": "-0.14",
            "tier": "A",
            "top1_cnt": "23675",
            "top4_cnt": "77618",
            "total": "350535",
            "unit_id": "DA_Leona19",
            "unit_rate": "0.383",
            "unit_s": "134410",
        }
    ],
}

EQUIP_RANK = {
    "result": 0,
    "data": [
        {
            "avg_rank": "5.15",
            "avg_rank_delta": "1.015",
            "build_rate": "0.739",
            "build_s": "259194",
            "item_id": "DA_GargoyleStoneplate",
            "tier": "C",
            "top1_cnt": "48403",
            "top4_cnt": "181219",
            "total": "350535",
        }
    ],
}

TRAIT_RANK = {
    "result": 0,
    "data": [
        {
            "avg_rank": "4.221",
            "avg_rank_delta": "0.202",
            "tier": "B",
            "top1_cnt": "24015",
            "top4_cnt": "86026",
            "total": "350535",
            "trait_id": "DA_Frontman19,2",
            "trait_rate": "0.446",
            "trait_s": "156273",
        }
    ],
}

HERO_RANKING = {
    "result": 0,
    "data": {
        "dtstatdate": "20261231",
        "period": "",
        "v_version_id": "",
        "details": [
            {
                "hero_id": "DA_Leona19",
                "list": [
                    {
                        "avg_rank": "3.458518",
                        "cycle": "20261231",
                        "top_1_rate": "0.246679",
                        "top_4_rate": "0.691297",
                        "use_rate": "0.014277",
                    },
                    {
                        "avg_rank": "3.505005",
                        "cycle": "20261230",
                        "top_1_rate": "0.238101",
                        "top_4_rate": "0.684659",
                        "use_rate": "0.014451",
                    },
                ],
            }
        ],
    },
}

EQUIP_RANKING = {
    "result": 0,
    "data": {
        "dtstatdate": "20261231",
        "period": "",
        "v_version_id": "",
        "details": [
            {
                "equip_id": "DA_GargoyleStoneplate",
                "list": [
                    {
                        "data": {
                            "avg_rank": "2.677741",
                            "cycle": "20261231",
                            "top_1_hero_id": "Sona19",
                            "top_1_hero_version": "DA",
                            "top_1_rate": "0.368776",
                            "top_4_rate": "0.827166",
                            "use_rate": "0.019957",
                        },
                        "hero_list": [
                            {"version": "DA", "hero_id": "Sona19", "hero_id2": "DA_Sona19"},
                            {"version": "DA", "hero_id": "Rakan19", "hero_id2": "DA_Rakan19"},
                        ],
                        "top_2_hero": {"version": "DA", "hero_id": "Rakan19", "hero_id2": ""},
                        "top_3_hero": {"version": "DA", "hero_id": "LeeSin19", "hero_id2": ""},
                    }
                ],
            }
        ],
    },
}

GROUP_LIST = {
    "result": 0,
    "data": {
        "dtstatdate": "20270101",
        "period": "20270101",
        "main_traits_data": [
            {
                "id": "winlineup_GROUP1",
                "group_id": "winlineup_GROUPA",
                "main_trait_list": ["10518"],
                "score": 2.3484890469949447,
                "info": {
                    "main_c_chess_id": "100601",
                    "main_assist_chess": ["100601"],
                    "list": [
                        {
                            "unit_id": "winunit_ONE",
                            "lineup_rank": "1",
                            "main_trait_list": [
                                {"trait_id": "10518", "chess_num": "6"},
                                {"trait_id": "10536", "chess_num": "3"},
                            ],
                            "sub_trait_list": [
                                {"trait_id": "10523", "chess_num": "2"},
                                {"trait_id": "10529", "chess_num": "1"},
                            ],
                            "lineup": ["100601", "100609"],
                            "core_chess": ["100601"],
                            "free_chess": ["100609"],
                            "main_c_chess": "100601",
                            "assist_chess": ["100609"],
                            "assist_chess_equip": ["DA_Morellonomicon"],
                            "main_c_chess_equip": ["DA_Bloodthirster", "DA_TitansResolve"],
                            "avg_rank": "3.1",
                            "avg_rank_diff": "0",
                            "use_num": "6551",
                            "use_rate": "0.0022",
                            "top_1_rate": "0.1871",
                            "top_4_rate": "0.8373",
                            "rune_id_group": ["DA_SubmitToThePit", "DA_Ascension"],
                            "unpopular_lineup": "0",
                            "second_assist_chess": "100609",
                            "second_assist_chess_equip": ["DA_Crownguard"],
                            "designate_equip_data": [
                                {
                                    "equip_rank": "4.0",
                                    "equip_name": "DA_Bodyguard19_Emblem",
                                    "use_num": "8517",
                                    "top_1_chess": "100609",
                                }
                            ],
                            "num": "8",
                            "star_dist_data": [
                                {
                                    "chess_id": "100601",
                                    "1_star_percent": "0.001984",
                                    "2_star_percent": "0.084492",
                                    "3_star_percent": "0.911654",
                                }
                            ],
                        }
                    ],
                },
            }
        ],
        "transfer_traits_data": [
            {
                "main_trait": ["10518"],
                "data": {
                    "main_c_chess": "100601",
                    "main_assist_chess": ["100601"],
                    "list": [
                        {
                            "lineup_rank": "1",
                            "main_trait_list": [{"trait_id": "10518", "chess_num": "6"}],
                            "sub_trait_list": [{"trait_id": "10523", "chess_num": "2"}],
                            "chess_lineup": ["100601", "100609"],
                            "transfer_trait_id_group": [{"trait_id": "10518", "chess_num": ""}],
                            "unpopular_lineup": "1",
                        }
                    ],
                },
            }
        ],
    },
}

ALL_DETAIL = {
    "result": 0,
    "data": {
        "dtstatdate": "20261231",
        "period": "20261231",
        "v_version_id": "",
        "id": "winlineup_AAAA",
        "augment_data": [
            {
                "rune_id": "DA_SubmitToThePit",
                "info": {
                    "avg_rank": "3.097279",
                    "use_rate": "0.037598",
                    "use_num": "1990",
                    "1_avg_rank": "3.609756",
                    "2_avg_rank": "3.099437",
                    "3_avg_rank": "3.065981",
                    "rune_id_rank": "1",
                },
            }
        ],
        "equip_data": [
            {
                "equip_type": "1",
                "list": [
                    {
                        "info": {"equip_id": "DA_Bodyguard19_Emblem", "equip_rank": "1"},
                        "list": [
                            {
                                "avg_rank": "2.1",
                                "chess_id": "100654",
                                "chess_rank": "1",
                                "top_1_rate": "0.3952",
                                "top_4_rate": "0.9355",
                                "use_num": "124",
                                "use_rate": "0.0146",
                            }
                        ],
                    }
                ],
            }
        ],
        "key_champion_data": [
            {
                "chess_id": "100601",
                "info": {
                    "1_star_percent": "0.001984",
                    "2_star_percent": "0.084492",
                    "3_star_percent": "0.911654",
                    "avg_rank": "3.870263",
                    "avg_rank_cycle": "0.024485",
                    "chess_rank": "1",
                    "equip_num": "2.948788",
                    "top_1_rate": "0.161049",
                    "top_4_rate": "0.630063",
                    "use_rate": "1",
                },
            }
        ],
        "key_champion_units_data": [
            {
                "chess_id": "100601",
                "equip_list": [
                    {
                        "equip_id": "DA_Artifact_LichBane",
                        "avg_rank": "3.365882",
                        "use_rate": "0.026111",
                        "use_num": "1382",
                        "equip_rank": "2",
                    }
                ],
            }
        ],
        "level_data": [
            {"degree": "8", "info": {"avg_rank": "3.6", "use_num": "21658", "use_num_percent": "0.4007"}}
        ],
        "lineup_data": {
            "assist_chess": ["100636"],
            "assist_chess_equip": ["DA_Morellonomicon"],
            "second_assist_chess": "100623",
            "second_assist_chess_equip": ["DA_Crownguard"],
            "lineup_population": "8",
            "avg_rank": "3.1",
            "avg_rank_diff": "0",
            "core_chess": ["100601", "100636"],
            "free_chess": ["100609"],
            "main_c_chess_equip": ["DA_Bloodthirster"],
            "top_1_rate": "0.1871",
            "top_1_rate_diff": "-0.0007",
            "top_4_rate": "0.8373",
            "top_4_rate_diff": "-0.0023",
            "use_num": "6551",
            "use_rate": "0.0022",
            "use_rate_diff": "0",
        },
        "mechanictrait_data": [],
        "more_lineup_add_data": [],
        "more_lineup_data": [],
        "level_change_lineup_data": [
            {
                "level": "8",
                "avg_rank": "4.7494",
                "list": [
                    {
                        "rank": "1",
                        "main_trait_list": [{"trait_id": "10518", "chess_num": "6"}],
                        "sub_trait_list": [{"trait_id": "10523", "chess_num": "2"}],
                        "lineup": ["100601", "100609"],
                        "main_c_chess": "100601",
                        "avg_rank": "3.1",
                        "top_1_rate": "0.1871",
                        "top_4_rate": "0.8373",
                        "use_num": "6551",
                        "use_rate": "0.0022",
                    }
                ],
            }
        ],
        "designate_equip_data": [
            {"equip_rank": "4.0", "equip_name": "DA_Bodyguard19_Emblem", "use_num": "8517", "top_1_chess": "100652"}
        ],
    },
}

EMPTY_DETAIL = {
    "result": 0,
    "data": {
        "dtstatdate": "",
        "period": "",
        "v_version_id": "",
        "id": "",
        "augment_data": [],
        "equip_data": [],
        "key_champion_data": [],
        "key_champion_units_data": [],
        "level_data": [],
        "lineup_data": {},
        "level_change_lineup_data": [],
        "designate_equip_data": [],
    },
}

POSITION = {
    "result": 0,
    "data": {
        "dtstatdate": "20261231",
        "period": "20261231",
        "v_version_id": "",
        "content_pos_data": [
            {
                "chess_id": "100601",
                "position_data": [
                    {
                        "AssignedBy": 0,
                        "position": {"x": "1", "y": "2"},
                        "rank": "1",
                        "score": "0.137117",
                        "use_rate": "0.12604",
                        "win_rate": "0.148194",
                    }
                ],
            }
        ],
        "excessive_content_data": [
            {
                "degree": "3",
                "lineup": ["100601", "100609"],
                "diff": {"added": ["100601"], "missing": []},
                "use_rate": "0.112306",
                "win_rate": "0.5152",
            }
        ],
        "excessive_content_data_top5": [],
        "final_pos_data": [{"chess_id": "100652", "rank": 1, "score": 0.200863, "x": "4", "y": "4"}],
    },
}

RESTRICTED = {"result": 101, "msg": "访问受限", "err_msg": "请求失败:not in white list, invalid acctype: "}
BAD_PARAM = {"result": 100, "msg": "网络异常", "err_msg": "请求失败:tft_lineup_rank:v1, request error, code: -1"}
OTHER_ERROR = {"result": 500, "msg": "服务异常", "err_msg": "internal error"}

CHESS = {
    "version": "16.24",
    "season": "2026.S19",
    "data": [
        {
            "chessId": "100601",
            "name": "da_jhin19.png",
            "displayName": "烬",
            "hero_EN_name": "DA_Jhin19",
            "price": "4",
            "races": ["爵士乐"],
            "jobs": ["枪手"],
            "raceIds": "DA_Jazz19",
            "jobIds": "DA_Hitmaker19",
            "skillName": "完美谢幕",
            "skillType": "主动",
        },
        {
            "chessId": "100602",
            "name": "da_leona19.png",
            "displayName": "蕾欧娜",
            "hero_EN_name": "DA_Leona19",
            "price": "3",
            "races": ["护卫"],
            "jobs": ["重装战士"],
            "raceIds": "DA_Bodyguard19",
            "jobIds": "DA_Frontman19",
            "skillName": "日蚀",
            "skillType": "主动",
        },
    ],
}

EQUIPS = {
    "version": "16.24",
    "data": [
        {
            "equipId": "93682",
            "type": "9",
            "name": "能量圣杯",
            "englishName": "DA_ChaliceOfPower",
            "effect": "提供25%法术加成",
            "keywords": "能量圣杯",
            "isShow": "1",
        },
        {
            "equipId": "93683",
            "type": "1",
            "name": "石像鬼石板甲",
            "englishName": "DA_GargoyleStoneplate",
            "effect": "提供护甲",
            "keywords": "石像鬼",
            "isShow": "1",
        },
    ],
}

HEXES = {
    "version": "16.24",
    "data": {
        "175515": {
            "id": "175515",
            "hexId": "95837",
            "type": "2",
            "name": "\\u9ad8\\u7ea7\\u8d37\\u6b3e",
            "augments": "DA_AdvancedLoan",
            "description": "\\u83b7\\u5f9724\\u91d1\\u5e01",
            "isShow": "1",
        },
        "175516": {
            "id": "175516",
            "hexId": "95838",
            "type": "1",
            "name": "\\u9ed1\\u5ba2",
            "augments": "DA_SubmitToThePit",
            "description": "\\u4e0d\\u53ef\\u6295\\u964d",
            "isShow": "1",
        },
    },
}

JOBS = {
    "version": "16.24",
    "data": [
        {
            "jobId": "10516",
            "traitId": "10516",
            "name": "法师",
            "characterid": "DA_Arcanist19",
            "introduce": "你的队伍获得法术加成<br><br>【法师】获得更多",
            "alias": "da_arcanist19.png",
            "level": {"2": "x", "4": "y"},
        },
        {
            "jobId": "10536",
            "traitId": "10536",
            "name": "重装战士",
            "characterid": "DA_Frontman19",
            "introduce": "获得护甲",
            "alias": "da_frontman19.png",
            "level": {"2": "x"},
        },
    ],
}

RACES = {
    "version": "16.24",
    "data": [
        {
            "raceId": "10518",
            "traitId": "10518",
            "name": "爵士乐",
            "characterid": "DA_Jazz19",
            "introduce": "演奏",
            "alias": "da_jazz19.png",
            "level": {"3": "x", "5": "y"},
        }
    ],
}

VERSIONCONFIG = [
    {
        "booleanPreVersion": False,
        "arrVersionLimit": ["16.24"],
        "stringName": "棱彩音乐盛典",
        "idSeason": "s19",
    }
]


def clone(value):
    return copy.deepcopy(value)


def proxy_response(alias):
    table = {
        "tft_recent_versions": VERSIONS,
        "tft_match_overview": OVERVIEW,
        "tft_lineup_rank": LINEUP_RANK,
        "tft_hero_rank": HERO_RANK,
        "tft_equip_rank": EQUIP_RANK,
        "tft_trait_rank": TRAIT_RANK,
        "tft_augment_rank": RESTRICTED,
        "tft_hero_ranking": HERO_RANKING,
        "tft_equip_ranking": EQUIP_RANKING,
        "tft_lineup_group_list": GROUP_LIST,
        "tft_lineup_all_detail": ALL_DETAIL,
        "tft_lineup_position": POSITION,
    }
    return clone(table[alias])


STATIC_FIXTURES = {
    "chess": CHESS,
    "equips": EQUIPS,
    "hexes": HEXES,
    "jobs": JOBS,
    "races": RACES,
    "versionconfig": VERSIONCONFIG,
}
