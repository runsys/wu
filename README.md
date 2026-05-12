使用帮助(Help):



wu command tool:

hash:

[--source=source directory; -s=;s=]

[--target=target directory ;-t=;t=]

[--bimerge=default false;bidirect merge;-bm=]

[--cleantarget=default false -ct=] 

[--cttcmp=default false;backup with file content compare; -cc=] 

[--sha1check=default false -sc=]

[--sha1spwd=16 bytes sha1s save password;dir can be one of src tar;-sp=;--sha1spwd,-sp terminal hide input]

[--srcaesfile=load old sha1s for src]

[--taraesfile=load old sha1s for tar]

[--overwritenewer=true over write newer in target;-on=]

[--nowubkf=no *.wubkf;-nb=]

[--sourcefiles=list of source file path;short command  -s -t --modtimeonly;-sf=;]

[--targetfiles=list of source file path;short command  -s -t --modtimeonly;-tf=;]

[--modtimeonly=modify time only;short command  -s -t -sf -tf;]



[--hashdir=to sha1 hash dir;short command  sha1sfile(load old) sha1spwd;hashdir=]

[--hashsame=hashdir output file;hashsame]

[--verifydir=to sha1 hash check dir;-vd=;short command  sha1sfile sha1spwd]

[--findsamesha1files=sha1s file for find same sha1 files;short command  sha1spwd;-fss=]

[--sha1sfile=to decrypt aes encrypted file;short command  sha1spwd]

[--extractprefix=extract prefix;-ep=]

[--compressfile=file path;short command  sha1spwd;-cf=]

[--compressdir=dir path;short command  sha1spwd;-cd=]



[--cleandir=dir;-cd]

[--cleantest=clean dir test;-cdt]

[--cleanwubkf=dir;short command  time;-cbf=]

[--cleanbylist=file or directory of list file;may suffix tab;-cbl=]



search file:

[--copyoutdir=copy out dir; -co=, co=, co dir;]

[--size=min,max(byte);one can be empty;-b=, b=]

[--time=min,max(2024-11-12T23:11:12);one can be empty;-d=, d=]

[--pathregex=path regex;-pr=, pr=]

[--pathexclregex=path exclude regex;per=]

[--contentregex=content regex;-cr=, cr=]

[--ff=find file only, default true;-ff=, ff=]

[--fd=find directory only, default false;-fd=, fd=]

[--depth=search depth;depth=]

[--searchdir=search dir;empty is current folder;-sd=, sd=]

[--sort=0 no sort,1 sort by size,2 sort by modify time, 3 sort by name;sort=]



monitor folder change:

[--monitor=true monitor source folder files;short command  source target;-mon=;-mon]

[--timeloop=seconds to scan source to backup;short command  -s -t [--time];-tl=]



mdict source file operate:

mdx_source_rewrite mdx_source_file output_mdx_source_file [replace replace_find replace_with] [replaceall replaceall_find replaceall_with] [regexreplace regexreplace_find regexreplacea_with] [stdmdxurlreplace replaceall_find(1st group is url to std)]

mdx_source_unique [output output_mdx_source_file] to_unique_mdx_source_files

mdx_source_append mdx_source_file append_files [add_prefix string] [add_suffix string] [rename_space name] [replace replace_find replace_with] [replaceall replaceall_find replaceall_with]

mdx_source_from_tncnn old_format_file:<title>\\nctt\\n\\n output_mdx_source_file



other:

[bk s=source_dir t=target_dir]

[csl count_sorted_list_file]

[unicode output_all_unicode_save_path]

[spider save_path [urlregex=url_regex] download_site_url]

[spidertask save_path [urlregex=url_regex] download_site_url]

[mirrorsite save_path [urlregex=url_regex] download_site_url]

[dl [save_dir] download_site_urls [save name]]

[ls dir; list dir files with size date dir1_file0;]

[FullPathRename|fpr rename_fullpath_regex重命名查找正则表达式 full_path_regex_replace_with(#num)  search_file_expression]

[PathNameRename|pnr  rename_fullpath_regex重命名查找正则表达式 file_name_regex_replace_with(#num)  search_file_expression]

[FileNameAddTimeSuffixRename|fnatsr filename_add_time_repalce_regex_find regex_replace(<empty>for empty,repeat time suffix) search_file_expression]

[FileNameOrdinalNumberRename|pnonr filename_add_ordinal_number_repalce_regex_find regex_replace(<empty>for empty,repeat num suffix) search_file_expression]

[FileExtensionReplace|fer old_extension new_extension search_file_expression]

[ReplaceFileContent|rfc replace_content_regex_find替换文件内容正则表达式_多行前缀(?ism) regex_replace_with(#num) search_file_expression]

[zip zip_archive_save_path search_file_expression]

[erase directory_to_erase;!!!every file in the folder will be erase!!!]

[SearchFileMove|sfm	seaarch_move_target_dir search_file_expression]

[cp source_path target_path;it can be with size time cr pr;]

[cptask|cpt source_path target_path;it can be with size time cr pr;copy with task file for maybe break]

[mv	source_path target_path]

[mvls lpath_list_file root_path target_path]

[rm search_file_expression]

[cat file_path;]

[mkdir dir_path;]

[ml source_path target_path ]

[msl make_subdir_link_source_path target_path ]

[mslf make_subdir_link_force_source_path target_path ]

[del path;]

[cmp path1 path2;]

[sha1 file_or_dir_paths save=save_file[#password] load=load_old_hash_file[#password]]

[sha256 file_or_dir_paths save=save_file[#password] load=load_old_hash_file[#password]]

[sha512 file_or_dir_paths save=save_file[#password] load=load_old_hash_file[#password]]

[md5 file_or_dir_paths save=save_file[#password] load=load_old_hash_file[#password]]

[createdd path size]

[rbn directory_for_find find_file_name;find file names replace by the newest file;]

[get [ra=true|false(default) reserve archive go package zip] [forceget] github_addr_or_list_file;get github packages]

[down github_addr_or_list_file;download github go packages]

[getl [ra=true|false(default) reserve archive go package zip]  [v= version for get] [forceget] github_addrs_or_list_file;get last release version github packages]

[lsv github_location  list out github go package version]

[getv [ra=true|false(default) reserve archive go package zip] [forceget] github_addr;vendor|vendor=true get go package to vender dir]

[fix [ra=true|false(default) reserve archive go package zip] [forceget] github_golang_package_addr;fix no exist go packages,it reserve list have cgo go files;]

[fixls [ra=true|false(default) reserve archive go package zip] [forceget] github_golang_package_addr;fix no or exist go packages]

[unzip [ra=true|false(default) reserve archive go package zip] github_golang_package_addrs_or_list_file]

[size files_list_file统计文件目录大小]

[lr find_line_regex replace_expr(#num) line_files行数据替换]

[gitc message_string提交到git仓库_多级仓库管理顶层同名目录名加.git]

[gitmvin (git仓库移动到当前目录, 多级仓库管理顶层同名目录名加.git)]

[gitmvout (git仓库移动到当前目录, 多级仓库管理顶层同名目录名加.git)]

[cu "字符串";显示字符串的unicode编码;]

[uc x(unicode_hex)|u(unicode_decimal);unicode编码显示为字符串;]

[goap go_analysis_package_dir(分析go包依赖并输出到包目录下面)]

[gotype go_analysis_package_type_dir(分析go包类型及函数)]

[goinherit go_analysis_package_type_dir(分析go包类型及函数)]

[gointerface go_analysis_package_interface_dir(分析go包类型及函数)]

[gopkgdep go_package_dependents_dir(分析go包类型及函数)]

[gocreatevender|gocv go_create_vender_package_dir]

[gozipmark mark_crrent_dir_zips_have_go_source_with_(go)]

[godirmark mark_crrent_subdirs_have_go_source_with_(go)]

[MarkDirByChildPathRegex|mdbcpr mark regex_for_current_dir]

[ListDirByChildPathRegex|ldbcpr regex_for_current_dir]

[dirname2filename dir_name_move_to_file_name_dir文件夹名字附加到文件名 search_file_parameter;short command dn2fn;]

[copyout copy_out_dir搜索并且复制出文件目录 search_file_parameter;short command co;]

[moveout move_out_dir搜索并移动出文件目录 search_file_parameter;short command mo;]

[fsp file_split_file_path:分割文件_后缀加.数字 size:分割后每个子文件大小]

[fmg file_merge_one_child_file:要合并的文件的指纹机路径]

[fcr file_content_replace_file_path 查找正则表达式_多行前缀(?ism) 替换正则表达式#num]

[frp file_path显示文件1MB内容路径 show_position文件数据位置]

[fwp file_path写文件1MB内容路径 show_position文件数据位置 内容文件路径]

[ftrunc file_path截断文件内容路径 show_position文件数据结束位置]

[fcopyout source_file_path文件路径 文件数据开始位置 文件数据结束位置 复制出文件路径]

[fcopyin target_file_path被写文件路径 被写文件数据开始位置 被写文件数据结束位置 要复制的源文件路径]

[fgen replace_content_regex_find文件生成模板查找正则表达式 regex_replace_with#num_` + "`" + `隔开_可以是列表文件每行新文件名:替换字符串 template_file]

[frdl files_read_index_line_line_number file...]

[xtt2mdx xuetutu_page_html_dir output_mdx_source_path]

[listuni to_uniuqe_file [out_file]]

[listsortuni to_sort_unique_file [out_file]]

[liststat to_sort_file [out_file]]

[listrm regex_for_remove to_sort_file [out_file]]

[listreserve regex_for_reserve to_sort_file [out_file]]

[distat dir_size_stat_path]

[disize dir_size_dir_path]

[digitsize git_dir_size_dir_path]

[dicsm compare_size_modtime_directory1 directory2]

[dicsmh|dicmp compare_size_modtime_or_hash_directory1 directory2]

[dich compare_hash_only_directory1 directory2]

[fiprefixmaxlen|fipm file_line_prefix_max_length_prefix file]

[filinemaxlen|film file_line_max_length_file]

[dehex decode_hex_string|hex_string_path]

[hex encode_hex_string|file_path]

[dedec decode_decemal_string|dec_string_path]

[dec encode_decemal_string|dec_string_path]

[deb64 decode_base64_string|base64_path]

[b64 encode_base64_string|base64_path]

[playpcmhex hex_pcm_data_or_file SampleRate=44100]

[playpcmdec dec_pcm_data_or_file SampleRate=44100]

[playpcm file_pcm_data SampleRate=44100]

[playpcmb64 base64.__pcm_data_or_file SampleRate=44100]

[wavfreq wav_file threshold=0.001]

[wavfilt1freq wavfile SampleRate=采样率 filtfreq=滤除频率 Q=品质因数 save=wavepath]

[wavfiltfreqrange wavfile SampleRate=采样率 freqlow=带宽下限频率 freqhi=带宽上限频率 Q=品质因数 save=wavepath]

[pcmhexfilt1freq  pcmdata_pcmfile SampleRate=采样率 filtfreq=滤除频率 Q=品质因数 save=wavepath]

[pcmdecfilt1freq  pcmdata_pcmfile SampleRate=采样率 filtfreq=滤除频率 Q=品质因数 save=wavepath]

[pcmhexfiltfreqrange  pcmdata_pcmfile SampleRate=采样率 freqlow=带宽下限频率 freqhi=带宽上限频率 Q=品质因数 save=wavepath]

[pcmdecfiltfreqrange pcmdata_pcmfile SampleRate=采样率 freqlow=带宽下限频率 freqhi=带宽上限频率 Q=品质因数 save=wavepath]

[http  port=80 path=file_or_content (addresss /uplod for upload)]

[https  port=443 path=file_or_content (addresss /uplod for upload)]

[sha1filecmp sha1file1(lien_format:file[tab]sha1) sha1file2]

[dircmp dir1 dir2]

[DirSumSha256 dir]

[DirCmpOutFullFile|dcoff dir1 dir2]

[FileKeyValFindNoVal|fkvfnv filepath]

[FileKeyValAllValUnique|fkkvavu filepath]

[FileKeyValAllKeyVal|fkvakv	filepath]

[FileKeyValReverseKeyValueSamePre|fkvrkvsp filepath]

[FileKeyValReverseKeyValue|fkvrkv filepath]

[FileKeyValKeySamePre|fkvksp filepath]

[FileLinesRemoveRepeat|flrr filepath]

[FileLinesRemoveRepeatSort|flrrs filepath]

[FileLinesRegexFilter|flrf filepath regex

[FileLinesRegexFilterSort|flrfs filepath regex]

[FileLinesRegexRemove|flrrm filepath regex]

[FileLinesRegexRemoveSort|flrrms filepath regex]

[FileLinesCompare|flc filepath1 filepath2]

[FileLinesUnique|flu filepath]

[FileLinesStatItemCount|flsic filepath]

[FileLinesSortUnique|flsu filepath]

[FileLinesRegexMatchDeleteUnique|flrmd filepath regex]

[FileLinesRegexMatchReserveUnique|flrmr filepath regex]

[FileTableSortColumn|ftsc filepath sep col]

[FileTableRegexFilter|ftrf filepath sep  regex col]

[FileTableRegexRemove|ftrr filepath sep  regex col]

[FileTableDeleteColumn|ftdc filepath sep  col]

[FileTableExchangeColumn|ftec filepath sep colfrom colto]



[FileTableUnique|ftu to_uniuqe_file colum [out_file]]

[FileTableSortUnique|ftsu to_sort_unique_file colum [out_file]]

[FileTableStatItemCount|ftsic to_sort_file colum [out_file]]

[FileTableRegexMatchDelete|ftrmd regex_for_remove to_sort_file colum [out_file]]

[FileTableRegexMatchReserve|ftrmr regex_for_reserve to_sort_file colum [out_file]]



[MemIndexDirHttp|idh dir_索引目录并启动网页搜索]

[MemIndexDirHttps|idhs dir_索引目录并启动网页搜索]

[enflate file_path [out_file_path]]

[deflate file_path [out_file_path]]

[enxz file_path [out_file_path]]

[dexz file_path [out_file_path]]

[DirFilesToStringAndJoin|dftsj dir]

[FilesToStringAndJoin|ftsj filen...]

[FilesJoin|fj filen...]

[FileSplit|fs sepsize filen...]

[GenerateGoBaseObjectTypeDoFunc|ggbotdf Type1|Type2|... BaseBaseRet [ErrRet=] [[ObjectTypePrefix] [ObjObjRet=] [ObjsObjRet=] [ObjObjsRet=] [ObjsObjsRet=] [ObjBaseRet=] [ObjsBasesRet=] [ObjsBaseRet=] [ObjBasesRet=] [BaseObjRet=] [BasesObjsRet=] [BasesObjRet=] [BaseObjsRet=] [BaseBaseRet=] [BasesBasesRet=] [BasesBaseRet=] [BaseBasesRet=] [ObjNilRet=] [BaseNilRet=] [NilObjRet=] [NilBaseRet=] ]

[GenerateGoBaseTypeDoFunc|ggbtdf Type1|Type2|... BaseBaseRet [BasesBasesRet] [BasesBaseRet] [BaseBasesRet] [ErrRet=]  [BaseNilRet=] [BasesNilRet=] [NilBaseRet=] [NilBasesRet=] ]

[ReplaceManyTimes|rmt file_be_replace replace_find_and_repplace_with_file(Find|Regex=\nReplace=[#1 is regex match 1...]\n...)]

[FileIndentLinesTrimLineUnique|filtlu filepath [outfilepath]]

[Help find]

[version show_version]

source directory's wubkignore.rules file:

	#:注解

	-:删除文件路径正则表达式

	+:从删除文件中保留路径正则表达式

	-d dirRegex:删除目录路径正则表达式

	+d dirRegex:从删除目录中保留路径正则表达式

	-w fileRegex ` + "`" + ` repWithOfDir:匹配文件删除替换规则目录路径正则表达式

	+w fileRegex:匹配文件删除替换规则目录匹配保留路径正则表达式

	-p :删除路径

	+p :保留路径

example:

wu -s=. -t=D:/test4/ --sha1check=true --sha1spwd=1111111111111612

wu -s=. -t=D:/test4/ --bimerge=true

wu -s=. -t=D:/test4/ --cleantarget=true

wu -s=. -t=D:/test4/ --overwritenewer=true

wu --hashdir=. --sha1spwd=1111111111111612

wu --veryfydir=. --sha1sfile="a.sha1s.wu.zflat" --sha1spwd=1111111111111612

wu --comparesha1sfile="a.sha1s.wu.zflat" --sha1sfile="b.sha1s.wu" --sha1spwd=1111111111111612

wu --sha1sfile="a.sha1s.wu.zflat" --sha1spwd=1111111111111612

wu --extractprefix=dir/ --sha1sfile="a.sha1s.wu.zflat" --sha1spwd=1111111111111612

wu --cleandir=.

wu -s=. -co=F:/aa -b=2000, -d=2025-01-12T11:11:11,

wu -sd=F:/aa -pr=exe -b=2000, -d=2025-01-12T11:11:11,

wu -s=. -t=D:/test4/ -mon

wu -s=. -t=D:/test4/ -tl=120

by wlb uwlb@qq.com 20240819-20260308

wlb软件交流QQ群:626303483

