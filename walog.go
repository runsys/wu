// walog by wangrlinrbo suirosu exgaya epowsal wlb iwlb@outlook.com exgaya@gmail.com from 20241230 all right reserved;
// 短名字就是为了输入快, 全部小写, 有缩写的用缩写, 不用下划线,直接连写全部小写
// range=rg, suffix=suf, prefix=pref, regex=rx, find=fd, match=ma, filepath=fi, dirpath=di, alpha=a, digit=d, alphadigit=ad,split=sp,replace=rp,
// repeat=re,hex=h,target=tar,path=pa,link=lk, any=a,quote=q, many=m,pointer=poi,permutation=pm,combination=cb,quicksort=qs,quicksortmultiple=qsm,
// number=n|num,ceiling=ceil,byte=uu,bit=bi,rune=ru, bytes=z, bits count=bin,bytes count=btn|bytes,integer and unsigned=iu, get=g, put=p,type=ty,
// nr=no recursive,
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/tls"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"io/ioutil"
	"log"
	"math"
	"math/big"
	"math/bits"
	"math/rand"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"encoding/gob"

	//"github.com/go-vgo/robotgo"

	"github.com/golang/snappy"
	"github.com/pierrec/lz4"
	"github.com/ulikunitz/xz"
	"gonum.org/v1/gonum/dsp/fourier"
)

var utf8bom = 0xefbbbf
var uagent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:135.0) Gecko/20100101 Firefox/135.0"
var enptodot4r string = "~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,/' \t\r\n" //punct for regex
var cnchars string = "峥画馃垫娶逅批枸馄湾且榊坐苯愉楔莳宛帛芿情溯呐曰仫你纰拥撕赔琨隔庄糨采特社拽挪司嘹鹬薯镒墩医斩龛绒镘雄坟攘诗酸护缉瘦笕芹鹿貅妒蹉雁材烤吩嚣正肚藏傲充阻奠畑蔼阜绩褐儆共镭俏棓痰胂茎吻婢购鄱肋裟毒奎旖屎途绛嗄懊岌搬浇绪缀陋埝婕鹏琰蔹厕纥蓂镦鹫潺瞪马尚蹑彼惶癜璘扳拴峰蹦阆雨鼠垟滥禺跺陉庆礤榛诀憾楹饥遇矣揠噘恬边亚癣癿苔铰刨怀讳倔瀚趴肆让荆侪谰幽财秫老闹暖淡彦袈栉溥恋挲枉依徜帚窕蛎颐秩梵牲咄哚煮萐泔朦瓷灞隅吶墀衬门炯勉涣虢咣浸褒叼拖处罻剌肤呵判游渤笊缩骂夷樱愠缘鞭万坌纸罩镧岩窑汭硼伪夙酥颉吨炷旬赂遛惠枣毋盔冧振杷计名奢簿艘键悪诒刃密禾茆姿趟肖虔鲜笈勘汗锢年怙根碟宜斥蔑诃侯楠硎敬濯者嗒审瘩貘妫恫梯仆唧郧蚓飘愕祺蹚逋喊苘史随畋祢稲囟庞肾了樽湍磕聊噼盼蕹坩扣悱绷似喇珐螣墒寒莎驸垭桥寻栳础衫临威対徽涅倘娱小焉秀先妤光阕咤觅兀笋诠仄族吆谆笺镜誉袁哆嚷秣核珍洪蝶阚霈喻槎芮芪噔挡市栗颔熥肝枭苛贰乙勖融杈截卖受祎魃挚率斌铂奚恻皆量壱畖牒盹悠渴掖雱开览华炳崾恰硖呼堠尿陟喜始炬绊负擀钦玥球女抡既杰昵酩防骷弧拿火烊早症增烟玡胁茶需岈狼每箍代徂枳榨腰豺钱厢篝螟戽梶邬噻苈常榄痊贬侨岭纱臌袅圃好羔珵筸耆劾弹咒妲僖痢筹愤涙虫呜牙戚挓捡睬虐伊圻枰芨鼓倴口瓒秘卍氧荇韶挹攫舔谯鸽榴囹巧耿草鳃士岛铮彧掀妻氮沁琢簇纵综佬嗐辛猥矸菘阉忠灵谋钢焓舛搴绘伶刍漾筜臶块梧铯庖棕竑箓腚舂锐骞孓凤诈呫悦越镔驮魔丰瞟猩麓谵檎泱掸蒸峑忍祈莪刑雯疬花垴帽茸蘩顼龇槇瀼蚺拜筮顽秕策证旎病趁步裳潴现镛岵影轶窦荏澴跄瘾虽祛事椰纬洁瘀烬碘后弥疗豳麝垒渥曳郝驯嗨慈巨镑扁鬣仗赈模洒倓句榻琚遢啶望饽驴扩蚁牧硚嘘堆跤磐洳焗葭迓弶挽短祟跻嫁牟綦苕时椭哭超笫谑崞杀炼螽貌骀鸵涌固焱碱山库停傈少翟侩俗洎蕙净条撅埲岏酪韫诚熨闺厍铆埇鹊治囚孀聒萧歆皂腭滕搁溪咩蓥莽育匕浜浆赓噫旋赤镖滔苹矿茁饺便壁蕈刹葡欠笑象也毡硌酶鑫锷堕担摘蓁扰郞痣咙炒撮邵赏扬蛾结丑吞村碳戌掠纤陬反呲弱耻绣谢陡将狗癌冷亲费遗乘渍嗡砺办闱伥珙穷淠玕渑习婊相箭缥邙宽峣脖动氨翃邦塘秃霎壳攀摹莼诋魄仡唰蹂郡瑾纽弊房醭隐龚扔穗鹦旭孺撸坨朐舜芍绿辔饵卐娆螳捣掷绌钻惆样淳蒿物导祚臻姥欣怒攒蒉镂骚奥持尔汶虮觎馓最纨嗉柳棨籁侬喣诞属御桓潍嫡害疹劫召手窍债初觊绥宗斟昶罢谴原啄项霉怨濒旧熙即恐焖矩蚝说众摆媾逵猿呤螨姹扶痍笞茧贸趿梗涕脍蜊严糕觞诂闫鳍鸨鸯碛玩酰落适兆呷橹溴巽榔律浰谬回湘薇径戈萱蒽鸿擦濞哟讹期甍辺锯镊兖奖燧藕遭雌客彝卺地琇羽锺历歇斜显犟袄叭炁钰糍诽啥奉霆沣疥佳陶活暴扉砰迟飞梭谀拭甘禛箱觑讫兑叉甑锥傅公鹙浙蝇冒暝羼帐襞冇忱斫妙叱伽契柱跷偈冉泛恨衰辈都腓豢渠澡迈鹳岣悄福谗迩革鳌派瑢鞍黟屺曹篥躁颢忽瀎蘸泖煽涩轱大抛漹鸪切励貂磷煳盆寰榼辄压呱机劬差驾改茹吕泉狰缪酚仕卦宁辫汝午寐滤获陇他惬恒蕉淙痧笨址封措诙丈冰馨麂洋缃憎搓茭镯滹茫视贯嘟硕泼踮踵追构哩昨疱苇油犸曜造膂浪磬目罘带溻突旵瘸炫祓耕跐迸娄慨揪标沙珏番垣硍辆熏程羸唢芫霸坑糊轧钠涪知误跟鸦乎抠砧芳讶吋孛猷腩嗝暄寇而沦粮泮亮催羰卡袂久翰蠢鸥鼾却厌褚辉辋靳去撂沥忐括翕厉娼茉蒗旺灯蛙谙刊吡獠煅祷稊见上汇下吴痫侥瓯邕汉褴隙靺佘咋排翔蔵但啪昝悯弛掎壕甾吹塑芝茅葳及鞨泷激裂墫崮缬柄筼绕龃溆萹蛭觏浉珣钤嫦谭虏阂铬唛淀骇嗅牯丕蹒印豆架殷仃锲瑗谟傥肩燕瘪直哈颈屑莨鹌槟殪捧椹膨实喂堵娴教窟蛤佰力郊泡籍蜻豚辩兵布霁蜚锌走募寿馍佚掘旷粽毽畦阮寂晾憬案佻娃钏惴涿鹜掺酃溍备荧贡畹肃蝌搜磴滨体前俯嵇擒渚臀亿屹妓蒙郴鲧仰卷萤躲狡咬湜胴锑蝗嵖舰掣谚罚魏媚榈务奂広廷献秭东亢缐嗖浚拳砣匝囍佞佤抨榷篾乌伐炊来沛诛逖冬劼轫挖蓿镓阪璪肛脿乍无虑寸梦焑稍缔蓍账阔晗朵拙转投略人卜犀吓培敛橱浈骋博德峿桉舱试个匾碗艄奘辊饰楣竽垓挑简保嗤赁泳稠莱允堺陌皛铜顿棍歧龟沾眨锚団择琐破飨呀寓癞媸悸伾鳗互碧端翩亳典藓跚麋漉箫卣烹疽瞰置檐沔郑咫译殆汲濑蛛锤楸氢鍌霓储毗讪刷囵茈踝靶敏欢唔寮浩涎玺窈删剧鼋蚤镶磜蜷什癔塞氕绍枷霏全损蟥鸬炽肺峨茏厩嗥袖孚瘴戏丘嗲铛和忿棺鄙饶黠凼街冲膜桶仅弈箜螯验助爱兕丞予冶叙饴柁殴礴签辣抻搞稻咪哉苏璧胖蓼讼链冥浊炔粼制垃轮嬷灾狍垡帆慷葬堨搡题凸垅臆霭吥甪怅诲承辚盘臊蓄渡妯虻拟棂衢拒疫浮絮调骸宾赚跶晌孪怂舢霖声蒹中远瀍稀详俺借膛吭岂战斐毫露墓姓峒晅从垠牡睢忾拼戮甩磁舨讯姒嵝卵坛玮腺赣镌儡剽漫轻撄劝娑悔苴赐钒碰酋抑飕吗吽执曦惮涵逮偿沧甚衣翥忆嘉形猎邝鸠亨幺篆罄莲挠滴疤苊非呸杖钚函苌移究蚌勋枫盂网穿霾栎外据枪甄跎郾俶把睫麦张扫潇眉绞萄例嘀蜀鹑帮沼辰偹洛荐浞灌济石票裕较隶复榕渗珠粟蜃蹭呻檄滠痈锃剿栏蒡盾箔滦澉蔬贮踉圳敝骄玢嗬恤甫跪叟炉滏滓蚶哋堪荡鼹垌氦榎腥鹤啐喳苍倚姝礼醉嘱峭桅艺掐清酷待悻様居琶逐恳漓轲魂哞堰揉檬郦啃嗓欺钩靠佗冻雀鼎玙湿笙囧宙党姊玲缰溅趔鲎卑喘茯折睁耦哽秽噜廿醛朊町疟仪虎谪埙杉脆辪仲枝弟龙挈褂镕厥尘唤披俪些袜陲蹇逊钟凫浑日驳尻帅蝲雇拄比苋哇岁猜洲氙翼达侗察周蹲葆菠弃悖蔚侦列型豁逶糅羟腧鳝泞矾祯荀嫣寡擘矛脒阙克桐载纪偏妖樟引思椎沄佐惩溉耠件湫箩蝈栀窸瞥趺埚狱注膻赶圉尸瑟莺峙烙参吉怕涨胤雉馋驻哌嘬甜礞包苜饿浍鹉决斧剑镉荠锦侮棱神邾彭瑁般丝肸聩鞠骅戗珞垞茔棣胚掇昏假尊罾扥缁茗憔揭砟汤哒晏傩莉娲紧谈氖熵撇关婴撷蔷蝙读岢顶壹婷范抄箐滢癖讣坼容悌碥妹完闵音汛襟淞饪鸶哺坭泫洹鲸攮敲践废栻晓箬爬租潆么孮另椑谄咻莞蟑找荩盏蟆副叠獾皤税笮侉挺黉挝荄玓莫评扎抵鋆垆徳屈澥乩吊噬蹿盗籽邓则瘊昭焰沏漏瘤肴暇独故耄羡翎迄嬗璐桁烦薏蚰被哦悉蕲涴肉颅剜榭矫忧扯晔朔裘唁季区舞缄杜滞艾菅鲟倬椒私聆晞痳很企圙胄赖凶畈鳅橙邗征殃险宅涝葜隋饹又惟松鲹晳铋蚕闩猕疃樵羊脘乱囱俩鲆珉琴技离戤泅甭芾坎棚缤贲入洙爷吃濮腮混踏咇近燊苄裔羞藻梁饼姆托芬觐娓稷资叨贫髦绨藜演努映凋师楚湮车古拉贞铦沱闰鱼愁汾彗毯焙玫写启肱踺梢狞靖龋宫譬掏渭夕拇墙家莒阎敕骗招民篷忙皿坝孬娜潘珈镣匪姚饲怼苟谷沪跳闳供坊串瓤部哐蓑衔跆颍掴犬幻姨巴洮矗筛蒲伝浣尪泄褓哨缎竹凰戦惘腋耍鄂颚县晃艳性捕彀捷斯眍硒尝尥岚逍阴孱淤专衷摭伫峁舫谅枇温茨覅忻洱娟摁漯妟祹乡偶寯惣窜辕首哧妗陂浬邯十啕该坡砻戒敞牺局徙墨篡绎乏吧孽揆浄瓴仵姣悰翱尧怔逄偕殳恢羲许钛凯叔赭踽旅法渝荪怵搠钳仁唾钊加垄刽线铁俸减蒨咴榃何幔藿佑菇侵桂瓜蔗晚锟湖抽感睡昃瘟钯咏商衙剡鸡崄绰柿盐眠编藁已替椅猇馅免燥诏滟贪刺栾求经陛匀林爸泰汴铿限劲禄绾要崧棒雾瑶岑纯馈祥蚱翳蜕唵涤钥锰棉晴菲覆徊珩翦臃咽喀干缑腹遐难啤钽楽讽睐菪挂江颌旃烘片稳蔫蛳嬉桎于框蜘速隰竿稣姻帕吝旯肢佃稼补坳槃况问爆噗涸痒院吁晧楫宿酉銮创宴矞薛七卅准旼蚂懒植晬鞋侏啬翁烂皇伙厦兽恸贼珂砂冮沿晥缺嫔惦雳勾蚪忘痱聪到座骢展葸拮汁纂偷硣溷衡阡雒妘枚粗膝诫鄣鲲亀婍绦雅啼灶盦隧嘢玉躺擂榆驶掬深硬笛篙啉槛呗侣否绮钾尴纶璟傻廉残义凳鸳徭膏园崂嵘柽辬邛冴符北狂长枋棋贝堮戛讧赋驱侠施飒骆啊垸汀币浴船锡坠栈濂钝濉蛰彣恍拂郛只太嘴湄獐畲馔勿吲饨庇曽毖瞋鹭态操查田稗荸赴哙唐齿粨聂右偃峄汹瀑彻晨哀墅高阅韩瘰续姐抿穹钣髋鲍岷犁柞它昼韧眵遣我疾脐她宏柬嗪履穰缆蚣蝠斛烧障唇阀檞贱发啁京昂距佝庭须悃穴罪菊如晁迢镟嘧谕硷还悫菀嫒玷拾元朳骨塌婪蓊裢喑惹细课昆沃烷孜惊赊尽翚挥橄诡钵余患西类帧靡掳鹁镇索蹁朽漖淖睇茼彤茬珽磡旗权沅邳辽遒猖识陪灭祖烩哝潼剩禅糟芗峤漆气避侃株痹苗萩冤泠搏舐握膺覃啻梓荭蝣敌茄逢傀喵伯筒癸品桷然场搅腴杵溶邸酂醍棠辑碍信懿臵议郏做碣著辅闽煺室椽涞盎羿躏陷岔怯抟缜愈益妆镀肼节趣运腙败杌浦自僰味环站胞蝼嘿汫腿镐馒孰愿衩骝惫玟胶阱揖汞畸占廓筑言挫父掂僵鸮徒逯哲困湃裤骑塄缋荤锇蜍醒牢瞻戳縻踪骏恩慢通瑕辱秋纣书台薄坦敷为崎蛆芙铀砾垾埕淬缕腑咁昱盖蝉搔熠得椁訾愦酊夏捋疲陀诵晕桧料伸荃匠围位认录烜铧鏖阇械磻散盲邻厝撼冗此惰愚眷粕酱飙倪攸央蓟薢哮墕嘛糠厚砒壑栲己杓携夼快锂怪更襄仿呋狙踊因数轴漠犷蹴兹柜邋妍涔呈熹栩汐瘠训铸淘琉抚擈止甬俣倌诉享啰谧疆疣羚萍僦断咸瓣月睿鲅喧幄瞑篮蝥铝澶酒窖篁卉建徉推煤芎俄脑彩瞧痦辗捅污虞冽押炙白蟠闭驷土弦豌滍蘅痪黩擎枞坍麻纳呢崽蝴摩癫继腻颠栓惛涓砚错吮唯芥葛潜翘犄窃过佼添所俱垇钡挎旴舵晋羹圩绑至稞膀蘑俘牝碎窄荣孕梏竜贴麟窿闲痤话麸州琥梆阵颦川解猫秤锕熔空罕鸭咳坚溧尓徘冕朱衅世嘏擢镩肯鄞术耘桠翡寞炜笔咐慎降矽钇乐淮蟒玄脓実礁肌一凖酐懂瑚豹峻装销龅杆津庐曙英蕃埃宰菩噪砍撬潢瘆芷仔升憙轳邡靥两埋芘青买聚耔奓嫉敦厄唷系嘌札浅纮镞旱杠洑跏芸捞救弩研倮闷驹黒缓钍璎闻厨珀翠苑柔焜伤羌辻臣骛娠缙蔈兴潝鲑茱镚蟋顺付犹蒜千潞蜉婉峪帖梃坯揻筐醐呓屠煦邀异弘栖慧氐锾伎堡盅岬漕凌芯考宪沉默冈圪蜥频鲊器芭棻沓釜怦检泽鳔咎安隆屡惋贿骊睑蛋铃搐辨像菉耐跋勒垯总渖缴踢邑亵勇赸路昀猝答拗剂必弓胸蒎铺妊床瓶诬循滃遏颤酵铐有椤横吠并洈琅琦邽郓丏暮的苁丢烺砝镬单堤合疯颛朋豫色煎琵皮篓给蓝岍鹮麾南笏筝诺谤赠孩泯巫竟翌奁缅看脾虹俐檀儋罂瘘蛊图庵匙崴谛貔击够赡锨雪算醇惕板歼谂垤放额堇懵菖蟾选擅栽繁仞效殄烃硝这喏嗽慌胭臬健咝响鼬智锜慕词念玖霞婆昙恙杭枹疑蒌蚧偎啦磊侈槊枨诌颏蛀蓬姫忌筲逸命圯郸黔傧揍烛胫囔魍筷溘硫躯烫蒯雩鹅迭应杼狸辐咯垢嬖屌状蛄凄唬界协崖赢浭湓头旨亦畅喉生箦缚赎憩旌磏绚讲抗涯釉拘疵勺扮输瑄臼瑮种取竞枯颁伈妸绽趾踞滁矜四舷鳖咖搪帜眙橼迫恿按壤雷桌缦绫湛热遵鬃厘胎钹同焊瑜撞淯痂圊嵋洽擤校洺章剔戎赵孑抢监胀掉氩震溟荫班秸妃满诅屋用二哪孝渣铲雹乔笼卧洄美莓婀照隽春嘣僧哏霰亏嶙洵蛉捐薫嘈埒秒胍崆砭定妇幕矬鹚蓓虱瞄钗燃怜澎夔府辟凉塍摧簕袤景素雕乳屁惨涑玑蟹姘嫘竺醺弗毅软勐娌心强戡酡池痨乖甲髓仙肪镁栟粱浓间骼功呕任獭摄亟仓咿窣兮叁谖鳙鸲整灏集三脏霄别可氟谱候寅矶臧兔忏祭叮噎轿鲁戊挣蘼贺刘拯莅殚狈藤爽疚谍赞逛檗濡巺邺姑荒疼累罗桑镡娥攥管鸟昧概削由嶂膈蚍逝垩埔档桨登守晟锅啡嚼岜沮糙聋乜萸寥彚瑭纭绯胪售夹谔髻赳妈螃醋骘妄瞒芦以羁芊讨囤理逗鹗涛耸埠爵乃宣寄堂烽魇宠篇渕褶魉嬿恽胧隍溢皖仑诓饮茑襁侄腈绔茇讷呛瞩歹豪页枕殿漩眺诸送叽惚鸰野卤槿织丸畜猪腆骰九殡沂澈嗜夺抹燮藐哑暂栅灼嶾掰梳臾液蠡辖镫股莸苓蛲宥捺蟀里各磅暹漱岸恶疮痿怎昺逞坪塅瞌袾呆帷红萋蛹塔笪殖茌醚丫曾溱锄凑唉胡歪痼能尤戍若讴鞥骧魅佩俚祉阶忝瀬灿果躇蓦水萆昔舅幂拦霜剁桃琮颇娇末退岐湉鹞罐联勃撤嗣畏竷袭谜赃赟巡曼举铅豉橛蓖军插烁猴簌绝亩桴泵纾踟孳殉设铭帏纲伦涮爨珊砜锹交亭龊河泻版眭号嵬员拨氚碶第几凹泓螺郭锴侍杳髅吸圈唑揣摸栋漂禁仍剥睹学獗猾痞脚谏佯探播新窘蚩霹兄徕莜释痛甙迂绵炎衲递风嚏屏趵某永粲戆瞅肓韭滘痄簸葺城拱脲艇抖痴母缭粤齑吼嗑荜黯龄砷裱棵昕摊斑篑喽塬曈淆钨底恣耀蕴挟狭语郯陕姜挤瞬店璈牍荚馗悲汕表赫进黛橡踹峦虾汪燎科凡刀宦酬酮巳袍渔夜涠怏寺炭荼骈喤届颧香蜇队妩巍宇港筵倏卢渊匈匣庑缮嘡督您王鞑俊婺贵雏掩楩舟倦恼盛膦僚摇俟团菝疙鄯殊轨琪挛琛嗷役腾诨介刎粉茜蹰丹叛狠揶懦泥剪姱谎邴旮熊迁颋授援阐当赅孔吾婶梅蔻遁怡撰眴芃葑跃锒嗦屉镎骥绸沩鹖掌朕钧凝煌杯踩娘微硗冼巩炕咾宋善淇邢浠疏甗蹶辇会蜡蝮着簪蛮裸规轭儿岫馁桀囿慰耋贤佶咦辍嫖廖菌波煲紊圐天倩化昉灰胆境搂令拆留磨触鄠卒澳蚬警逃那楮槠瞿莴黎内拌槽螅窝籼良营钙啧奴庶才仨驰委恃瑛酄腌钮们耶迦峃扛洧铙匋嘁重镍乓吖欲农归谲称褛雍诊堑胜缠遂卸咛含褪伟泊牦冠粪诘郢媒崃岖笹胃兢奶胥访澍电洼消汩澜鱿晰树狲违锭养垮嫌樨粳墘婿螫镏髹圹绺抬韬诧捂苞舀滩甥璜叹猛锽汽郁铉龈噩淋盯虒柯柴畴稹脊酿帝漈透祸焕倍岘镝谦铣馐半璋瓮鄚呦挨祀急沫僳喹葚饱友淹绶钴皓蜴询鲇凭臭划蹄跛妮想砬祁腼争匆预八瓦鉴拊蓣啮晦砥邃靛兼唱塾謦皑笤嵩易畔肮钎俑沤价咀尬潦疖臂薰倡坞疔礽柚熘彷碚统铢伍弑狒舒酣塝摒淫作贻牌阄浔忖殓弼跑藩丐盈桢氪耒领伞收曝笃誊份嚯檩枢姬淑劳咂淅邱驼帱赦奋筋致航萎国羫食恭朴怄确鹃豇剎零淄示迥嗯沐穆危膘鬓瑞璃氤篱鄢埌嶷陔鬼朝璇烨玻侧嬛媛纫失广嶝纩茂药镲壬多毂猗秧缇域或肘荥奏稽箸浒甡忑醴云冢撵圭拐瀛痲盱童迎馏夯度捏斡炮焯豊跌兿劭鸣渎苒徇氓出紫鸹沭粘窒凿铍庠汨喷段荌蛔碾舁帼捉方膊仟枥迤遴在敖珺辏悍割飚氘烈贽泌虚腔醑喙撒堎杞流袒僻滚浯奔桲黜劣锻洞蛐兰漳馑坤拣薤镳秉糌宓旻蜢请优俦谊不产觉蹬珥瞎昄猬碑帘幢垛鲭蓉讥郇鹰狎蒺纠观鼐粥袋阳责省膑闯汈汜行今皎恕斤澧丙卞闸恪芽禽晖恵摛黏杨焚愎瀞郄狄骠换滋踌休咕媲陵质俎妾聿血润滇本妥暨萃吵稔暧篌醌亘揽淦溺米级阖再囫薹匡嵌舲隗蜓辘庙崇百缢莘醪册射饷促垧煜道旁荨潭猢祠脱苡杂柘娩沚钓庾文尖悟垕庚颜耷蕄靼捻葫郫夫修崟眯舶俨嘞漷萼崔泃湔玳式掮缨啷圣谓鹂柏琬星涟玎荔铎阗吐搀骡犍蒋诩攻海菏卓欧尉茴指瓿立辙咧懋砸唏填绅没陨听幡牵迷児暑澌莠徨殇绢邪之券是廊椴武澄冯层妞穂普渐缝惯耳弯浃煞蛇井提荷枧苣鲤澹笆痘硅势噶皈署囡垂黢存耙迹熄褡柑嚎拓忒支淝诰蹈邰孙幅涂碴孢慑岳悚眼富岞扇艮垱廙嘲报斋值匹埗孵饬鳄炸缫诿颗控橘矮笠胺嗔尕嫩骁鬻睾歉蹍遨陆凛庸拧渲砖竭雎主卿木簧荞巌扼逼诱葵醯抉郪呃跹黝乞厮绳璆椿潮芴苫蜿宝撺彬漭犯琼腐铷嘶孟六巉圆胯梨住摈扪瓢终利工驿匍幌阑洸萘谌辜酗针壶琍涡蜜订睛芩揲弋愣苦颡盥抒斓屿幸镰鬟分彰氏阈死胗贩帙桩纷纹渌蹩泾钉尼巾赜邂贠锆硇蔽牛遥五惑染胛嘎忸齐金铡禹葱蔺蕾乒兜铵禇虬尺芜砌官骜喝怖槁碌萦鹘伉向楞羧訇躬鳞崩悬汰茐奈摔靴泸蕨测霨倭咚溃竣遍寨巅毓鎏饯志楂刚格陈匮蚜屯潸秆肽肿董呣均蕤闾墉扭拔珅逾幼愧变裙腕锣媳楼喾颖荟束倥葩蹊埭夸傕焘郎曲砢剃脸雠佧倜锁使唆柩柒俾告毛寝款酞氡估暗邈黍等络扈沟男娣嵛唳浛薮肠箕蒂嗵椟傣屐荻戴拈贾麒刁疸魑炘璨拍李杲鄄嚓岿赌钜弁捍秦组翀叶噤毁痉返冀息舌起韦咱犊谩谠谐腊对搭侹糖褎奄烯面沈锋悴衍脉萌鲠隈吟怩钿捶逑捌黑咔娅歙苷论卫坂除佣庀肥裆轵鹆旸拻辞岙歩沸锗凪剐肇萨樯顷嗟膳诶阊坻未暾骐哄啸訚泗鲫惧甸宸平析踅妪字憋蕊郅叵饭珲蜱槌洗喱矢缈氅刮鼻奸侑记靓鲨滂禀连懈韵浏希弄户撑罡丛伏莹眄翅艰诳锉闪馀坏憨擞蹼哗楷焦誓扑芋诣叫左崭次馊俵胳唠糜静鲖憧述胙毕潋糯巢泣毙蜈勤垦灸铄亥瞠痕轸翊芒谶双堽劂打粒蛟酆嫂成漪熬菡奇尹锵真耗附妨怆钼剖席氛谡赘岱抱遮基昊淌郗惭薪瑙森獒沌筱角丧孤羯窥筻钞具婧维菁聃擥绉姗盒胰隼劈壮缸荦传洣蚀鸾服祝皱踎氯畚晷郜与啾蔓蝎隘奕筠倾咆迳鞅顾尾贷畛婵序往刻纺袱蔡狐丁気邮圜巯腱蜗犒缏荘铗鳏厅职涉肟延昌烔霍盟泪啜玹箴篦铠颂崛瘁睽萏欯瘫舣咨痔扦眈嚒堌朗亜哥詹迪宕熛逆斗裴摞黄熟餐倨峡徐迅身捆狩跨抓莆璞稚罔佛汧酯邹敢杏申低康背氰眸瞳聘扒揄祜茵佺崀酝揩晶菱配儒岗翻蜒扐点轰爻蜂戸牤颊丽巷菜蠹逻恺明耪髯伺竖惺狮赛囊嵯群泺耽屣拎颓裨肄薜谨铨银濠蚯谣诤攦爹嘻晒氲宵踱坬忡接喃嘚槐樊滑稿坷嵊趋桔练业喋褥鹄皴婚卟戟觥哎筌砀硐意璀拢棘舸鞘伴彪炖菽君汊珑瘙睦缛拷极晤瀣爪琳蠕裹勍就涧裁錾政牁疡驭渺璠铳磙艴厂圄窗噱套瑰舍湟馥圾悼旦粹锈匿吱捎搽哼轩际牂阿偻怠赉鲢噢码眩子眶螂谁佟傍仇挞积骤描皋禧粑脯鸢吏峋玛亡惜沢精蚊赝魁埂夭沆阁倒曩瑷磺筏蹋啵洇馆叩炀沽洚碉窠胱脂俭喔谒货足龌桦憷磋疝其卯镆源煊酌柠歌葶琏约漋轼蜣溜墟乾萝藦眬藉嫚榜锏鳟鲳蝾螈铱鸷胨榫鲙嘤锔趼殍钌锫戾橇蛏芡曚酏俞瞭薅〇伢伧偌偬僮刈匐吒哔喟嗫嗳嘕嚅堞壅姽娈娉婳屃岧嵴弭彘徵忪怃恹愫慵懑戕捩捭搰撩杪柮栌桄桕桡桤桫桯桹梼梿棽椋楦榇榉榧榾槭槺檠殒毳毵毷氆氇氉汆洫淼湎湲潲潾瀌炝炻焌煸熳犏犰犴狉狯狳狴狷狺狻猁猊猞猡獉獕琊畿疠疳疴瘌瘐瘢瘿癯皙皲眇睨瞽矍砦硪硭碜碡礅窨窳竦筚箅篼籴绡罴罹肫肷脬舆苎茛萁蒴蓠虿蚴蜮衄衮裰謇讦诟诮豕貉赑趄趸跖跬踯蹀蹡躅辎逡遑遽醮钺铓铤铩铫锱镗镢阒陁韪颀颞飓餮饕驽骶髂髌髫髭鬈魆鲂鲈鲌鲐鲚鲛鲞鲡鲣鲥鲮鲱鲵鲻鳁鳇鳊鳐鳓鳕鳜鳡鸩鸱鸸鸺鹇鹈鹋鹎鹕鹠鹡鹧鹩鹪麇麈黧黪黾鼙鼟鼢鼯齁齉龉凇蠓鞣瓠礓葙槲蠊荽蘖虼菰杧荬艿跗骺枲薷蕺髑蓐嬴於欎璩郤钭麹呒呯嗞囷垚妣扞捱搧撙棫溏獴砹祂祗糗胝胼艏菈蛞蝓蝰裎褔赀跩鐾钔钕铕铼锝镅镥镱鲔鲶鲷鳀铟铽铊锶铈钐镨钷钋镤锘铌馕芈鹨锍铹铑钪锎钬锪铪鲴钆鲼镄钫铒堙鸫岽铥鲽砗钸飑滗锛媪锿铖碁砼噌犇婠酹樗磑昇豸孃饸洌"
var CnPuncts string = "·»–—―‘’“”•…›∕─│▪●、。〃〈〉《》「」『』【】〔〕〖〗丨！＂％＆（）＋，－．／：；＜＞？［］｛｜｝～"
var chsps string = "　"
var grchars string = "ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΡΤΥΦΧΨΩαβγδεζηθικλμνξοπρςστυφχψωϕϵ∏∑"
var enchars string = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
var enpts string = "~`!@#$%^&*()_+-={}|[]\\:\";'<>?,./'"
var enpts4r string = "~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,./' \t\r\n" //punct for regex
var ensps string = " \r\n\t"
var digits string = "0123456789"
var moneypts string = "$¥฿￡￥"
var tunits string = "℃℉"
var cncharsm = make(map[rune]bool)
var tmre = regexp.MustCompile("\\d{4}[-/\\\\]\\d{2}[-/\\\\]\\d{2}[ T]\\d{2}:\\d{2}(:\\d{2}([.][0-9]+)?)?")
var numre = regexp.MustCompile("[\\-]?[0-9]+([.][0-9]+)?([eE][\\-]?[0-9]+)?")
var pire = regexp.MustCompile("^[0-9]+$")
var nire = regexp.MustCompile("^[\\-]?[0-9]+$")
var ire = regexp.MustCompile("^[+\\-]?[0-9]+$")
var ststmaxmodtmre = regexp.MustCompile("^v[0-9]+$|.*[.]zip$|.*[.]tar.gz$|.*[.]exe$|^[a-zA-Z0-9_\\-]+$")
var uniletter = enchars + cnchars
var uniletterre = regexp.MustCompile("[" + enchars + cnchars + "]")
var uniletterdigitre = regexp.MustCompile("[" + enchars + cnchars + digits + "]")
var uninamere = regexp.MustCompile("[" + enchars + cnchars + digits + "_]+")
var symre = regexp.MustCompile("([ \t]+|[\r\n]+|[`][^`]*[`]|{|}|[\\[]|[\\]]|[(]|[)]|[\\+]|[-]|[*]|[*][*]|[/]|[%]|&|[|]|~|^|<<|>>|&^|[+]=|-=||[*]=|/=|%=|&=|[|]=|^=|<<=|>>=|&^=|&&|[|][|]|[+][+]|[-][-]|==|<|>|=|!||!=|<=|>=|:=|...|,|.|;|:|[?]|#)")
var psr = regexp.MustCompile("[/\\\\]+") //path seporate regex
var epsr = regexp.MustCompile("[:;]+")   //env path seporate regex
var domainexts = map[string]bool{"aaa": true, "aarp": true, "abb": true, "abbott": true, "abbvie": true, "abc": true, "able": true, "abogado": true, "abudhabi": true, "ac": true, "academy": true, "accenture": true, "accountant": true, "accountants": true, "aco": true, "actor": true, "ad": true, "ads": true, "adult": true, "ae": true, "aeg": true, "aero": true, "aetna": true, "af": true, "afl": true, "africa": true, "ag": true, "agakhan": true, "agency": true, "ai": true, "aig": true, "airbus": true, "airforce": true, "airtel": true, "akdn": true, "al": true, "alibaba": true, "alipay": true, "allfinanz": true, "allstate": true, "ally": true, "alsace": true, "alstom": true, "am": true, "amazon": true, "americanexpress": true, "americanfamily": true, "amex": true, "amfam": true, "amica": true, "amsterdam": true, "analytics": true, "android": true, "anquan": true, "anz": true, "ao": true, "aol": true, "apartments": true, "app": true, "apple": true, "aq": true, "aquarelle": true, "ar": true, "arab": true, "aramco": true, "archi": true, "army": true, "arpa": true, "art": true, "arte": true, "as": true, "asda": true, "asia": true, "associates": true, "at": true, "athleta": true, "attorney": true, "au": true, "auction": true, "audi": true, "audible": true, "audio": true, "auspost": true, "author": true, "auto": true, "autos": true, "aw": true, "aws": true, "ax": true, "axa": true, "az": true, "azure": true, "ba": true, "baby": true, "baidu": true, "banamex": true, "band": true, "bank": true, "bar": true, "barcelona": true, "barclaycard": true, "barclays": true, "barefoot": true, "bargains": true, "baseball": true, "basketball": true, "bauhaus": true, "bayern": true, "bb": true, "bbc": true, "bbt": true, "bbva": true, "bcg": true, "bcn": true, "bd": true, "be": true, "beats": true, "beauty": true, "beer": true, "berlin": true, "best": true, "bestbuy": true, "bet": true, "bf": true, "bg": true, "bh": true, "bharti": true, "bi": true, "bible": true, "bid": true, "bike": true, "bing": true, "bingo": true, "bio": true, "biz": true, "bj": true, "black": true, "blackfriday": true, "blockbuster": true, "blog": true, "bloomberg": true, "blue": true, "bm": true, "bms": true, "bmw": true, "bn": true, "bnpparibas": true, "bo": true, "boats": true, "boehringer": true, "bofa": true, "bom": true, "bond": true, "boo": true, "book": true, "booking": true, "bosch": true, "bostik": true, "boston": true, "bot": true, "boutique": true, "box": true, "br": true, "bradesco": true, "bridgestone": true, "broadway": true, "broker": true, "brother": true, "brussels": true, "bs": true, "bt": true, "build": true, "builders": true, "business": true, "buy": true, "buzz": true, "bv": true, "bw": true, "by": true, "bz": true, "bzh": true, "ca": true, "cab": true, "cafe": true, "cal": true, "call": true, "calvinklein": true, "cam": true, "camera": true, "camp": true, "canon": true, "capetown": true, "capital": true, "capitalone": true, "car": true, "caravan": true, "cards": true, "care": true, "career": true, "careers": true, "cars": true, "casa": true, "case": true, "cash": true, "casino": true, "cat": true, "catering": true, "catholic": true, "cba": true, "cbn": true, "cbre": true, "cc": true, "cd": true, "center": true, "ceo": true, "cern": true, "cf": true, "cfa": true, "cfd": true, "cg": true, "ch": true, "chanel": true, "channel": true, "charity": true, "chase": true, "chat": true, "cheap": true, "chintai": true, "christmas": true, "chrome": true, "church": true, "ci": true, "cipriani": true, "circle": true, "cisco": true, "citadel": true, "citi": true, "citic": true, "city": true, "ck": true, "cl": true, "claims": true, "cleaning": true, "click": true, "clinic": true, "clinique": true, "clothing": true, "cloud": true, "club": true, "clubmed": true, "cm": true, "cn": true, "co": true, "coach": true, "codes": true, "coffee": true, "college": true, "cologne": true, "com": true, "commbank": true, "community": true, "company": true, "compare": true, "computer": true, "comsec": true, "condos": true, "construction": true, "consulting": true, "contact": true, "contractors": true, "cooking": true, "cool": true, "coop": true, "corsica": true, "country": true, "coupon": true, "coupons": true, "courses": true, "cpa": true, "cr": true, "credit": true, "creditcard": true, "creditunion": true, "cricket": true, "crown": true, "crs": true, "cruise": true, "cruises": true, "cu": true, "cuisinella": true, "cv": true, "cw": true, "cx": true, "cy": true, "cymru": true, "cyou": true, "cz": true, "dad": true, "dance": true, "data": true, "date": true, "dating": true, "datsun": true, "day": true, "dclk": true, "dds": true, "de": true, "deal": true, "dealer": true, "deals": true, "degree": true, "delivery": true, "dell": true, "deloitte": true, "delta": true, "democrat": true, "dental": true, "dentist": true, "desi": true, "design": true, "dev": true, "dhl": true, "diamonds": true, "diet": true, "digital": true, "direct": true, "directory": true, "discount": true, "discover": true, "dish": true, "diy": true, "dj": true, "dk": true, "dm": true, "dnp": true, "do": true, "docs": true, "doctor": true, "dog": true, "domains": true, "dot": true, "download": true, "drive": true, "dtv": true, "dubai": true, "dupont": true, "durban": true, "dvag": true, "dvr": true, "dz": true, "earth": true, "eat": true, "ec": true, "eco": true, "edeka": true, "edu": true, "education": true, "ee": true, "eg": true, "email": true, "emerck": true, "energy": true, "engineer": true, "engineering": true, "enterprises": true, "epson": true, "equipment": true, "er": true, "ericsson": true, "erni": true, "es": true, "esq": true, "estate": true, "et": true, "eu": true, "eurovision": true, "eus": true, "events": true, "exchange": true, "expert": true, "exposed": true, "express": true, "extraspace": true, "fage": true, "fail": true, "fairwinds": true, "faith": true, "family": true, "fan": true, "fans": true, "farm": true, "farmers": true, "fashion": true, "fast": true, "fedex": true, "feedback": true, "ferrari": true, "ferrero": true, "fi": true, "fidelity": true, "fido": true, "film": true, "final": true, "finance": true, "financial": true, "fire": true, "firestone": true, "firmdale": true, "fish": true, "fishing": true, "fit": true, "fitness": true, "fj": true, "fk": true, "flickr": true, "flights": true, "flir": true, "florist": true, "flowers": true, "fly": true, "fm": true, "fo": true, "foo": true, "food": true, "football": true, "ford": true, "forex": true, "forsale": true, "forum": true, "foundation": true, "fox": true, "fr": true, "free": true, "fresenius": true, "frl": true, "frogans": true, "frontier": true, "ftr": true, "fujitsu": true, "fun": true, "fund": true, "furniture": true, "futbol": true, "fyi": true, "ga": true, "gal": true, "gallery": true, "gallo": true, "gallup": true, "game": true, "games": true, "gap": true, "garden": true, "gay": true, "gb": true, "gbiz": true, "gd": true, "gdn": true, "ge": true, "gea": true, "gent": true, "genting": true, "george": true, "gf": true, "gg": true, "ggee": true, "gh": true, "gi": true, "gift": true, "gifts": true, "gives": true, "giving": true, "gl": true, "glass": true, "gle": true, "global": true, "globo": true, "gm": true, "gmail": true, "gmbh": true, "gmo": true, "gmx": true, "gn": true, "godaddy": true, "gold": true, "goldpoint": true, "golf": true, "goodyear": true, "goog": true, "google": true, "gop": true, "got": true, "gov": true, "gp": true, "gq": true, "gr": true, "grainger": true, "graphics": true, "gratis": true, "green": true, "gripe": true, "grocery": true, "group": true, "gs": true, "gt": true, "gu": true, "gucci": true, "guge": true, "guide": true, "guitars": true, "guru": true, "gw": true, "gy": true, "hair": true, "hamburg": true, "hangout": true, "haus": true, "hbo": true, "hdfc": true, "hdfcbank": true, "health": true, "healthcare": true, "help": true, "helsinki": true, "here": true, "hermes": true, "hiphop": true, "hisamitsu": true, "hitachi": true, "hiv": true, "hk": true, "hkt": true, "hm": true, "hn": true, "hockey": true, "holdings": true, "holiday": true, "homedepot": true, "homegoods": true, "homes": true, "homesense": true, "honda": true, "horse": true, "hospital": true, "host": true, "hosting": true, "hot": true, "hotels": true, "hotmail": true, "house": true, "how": true, "hr": true, "hsbc": true, "ht": true, "hu": true, "hughes": true, "hyatt": true, "hyundai": true, "ibm": true, "icbc": true, "ice": true, "icu": true, "id": true, "ie": true, "ieee": true, "ifm": true, "ikano": true, "il": true, "im": true, "imamat": true, "imdb": true, "immo": true, "immobilien": true, "in": true, "inc": true, "industries": true, "infiniti": true, "info": true, "ing": true, "ink": true, "institute": true, "insurance": true, "insure": true, "int": true, "international": true, "intuit": true, "investments": true, "io": true, "ipiranga": true, "iq": true, "ir": true, "irish": true, "is": true, "ismaili": true, "ist": true, "istanbul": true, "it": true, "itau": true, "itv": true, "jaguar": true, "java": true, "jcb": true, "je": true, "jeep": true, "jetzt": true, "jewelry": true, "jio": true, "jll": true, "jm": true, "jmp": true, "jnj": true, "jo": true, "jobs": true, "joburg": true, "jot": true, "joy": true, "jp": true, "jpmorgan": true, "jprs": true, "juegos": true, "juniper": true, "kaufen": true, "kddi": true, "ke": true, "kerryhotels": true, "kerryproperties": true, "kfh": true, "kg": true, "kh": true, "ki": true, "kia": true, "kids": true, "kim": true, "kindle": true, "kitchen": true, "kiwi": true, "km": true, "kn": true, "koeln": true, "komatsu": true, "kosher": true, "kp": true, "kpmg": true, "kpn": true, "kr": true, "krd": true, "kred": true, "kuokgroup": true, "kw": true, "ky": true, "kyoto": true, "kz": true, "la": true, "lacaixa": true, "lamborghini": true, "lamer": true, "land": true, "landrover": true, "lanxess": true, "lasalle": true, "lat": true, "latino": true, "latrobe": true, "law": true, "lawyer": true, "lb": true, "lc": true, "lds": true, "lease": true, "leclerc": true, "lefrak": true, "legal": true, "lego": true, "lexus": true, "lgbt": true, "li": true, "lidl": true, "life": true, "lifeinsurance": true, "lifestyle": true, "lighting": true, "like": true, "lilly": true, "limited": true, "limo": true, "lincoln": true, "link": true, "live": true, "living": true, "lk": true, "llc": true, "llp": true, "loan": true, "loans": true, "locker": true, "locus": true, "lol": true, "london": true, "lotte": true, "lotto": true, "love": true, "lpl": true, "lplfinancial": true, "lr": true, "ls": true, "lt": true, "ltd": true, "ltda": true, "lu": true, "lundbeck": true, "luxe": true, "luxury": true, "lv": true, "ly": true, "ma": true, "madrid": true, "maif": true, "maison": true, "makeup": true, "man": true, "management": true, "mango": true, "map": true, "market": true, "marketing": true, "markets": true, "marriott": true, "marshalls": true, "mattel": true, "mba": true, "mc": true, "mckinsey": true, "md": true, "me": true, "med": true, "media": true, "meet": true, "melbourne": true, "meme": true, "memorial": true, "men": true, "menu": true, "merck": true, "merckmsd": true, "mg": true, "mh": true, "miami": true, "microsoft": true, "mil": true, "mini": true, "mint": true, "mit": true, "mitsubishi": true, "mk": true, "ml": true, "mlb": true, "mls": true, "mm": true, "mma": true, "mn": true, "mo": true, "mobi": true, "mobile": true, "moda": true, "moe": true, "moi": true, "mom": true, "monash": true, "money": true, "monster": true, "mormon": true, "mortgage": true, "moscow": true, "moto": true, "motorcycles": true, "mov": true, "movie": true, "mp": true, "mq": true, "mr": true, "ms": true, "msd": true, "mt": true, "mtn": true, "mtr": true, "mu": true, "museum": true, "music": true, "mv": true, "mw": true, "mx": true, "my": true, "mz": true, "na": true, "nab": true, "nagoya": true, "name": true, "navy": true, "nba": true, "nc": true, "ne": true, "nec": true, "net": true, "netbank": true, "netflix": true, "network": true, "neustar": true, "new": true, "news": true, "next": true, "nextdirect": true, "nexus": true, "nf": true, "nfl": true, "ng": true, "ngo": true, "nhk": true, "ni": true, "nico": true, "nike": true, "nikon": true, "ninja": true, "nissan": true, "nissay": true, "nl": true, "no": true, "nokia": true, "norton": true, "now": true, "nowruz": true, "nowtv": true, "np": true, "nr": true, "nra": true, "nrw": true, "ntt": true, "nu": true, "nyc": true, "nz": true, "obi": true, "observer": true, "office": true, "okinawa": true, "olayan": true, "olayangroup": true, "ollo": true, "om": true, "omega": true, "one": true, "ong": true, "onl": true, "online": true, "ooo": true, "open": true, "oracle": true, "orange": true, "org": true, "organic": true, "origins": true, "osaka": true, "otsuka": true, "ott": true, "ovh": true, "pa": true, "page": true, "panasonic": true, "paris": true, "pars": true, "partners": true, "parts": true, "party": true, "pay": true, "pccw": true, "pe": true, "pet": true, "pf": true, "pfizer": true, "pg": true, "ph": true, "pharmacy": true, "phd": true, "philips": true, "phone": true, "photo": true, "photography": true, "photos": true, "physio": true, "pics": true, "pictet": true, "pictures": true, "pid": true, "pin": true, "ping": true, "pink": true, "pioneer": true, "pizza": true, "pk": true, "pl": true, "place": true, "play": true, "playstation": true, "plumbing": true, "plus": true, "pm": true, "pn": true, "pnc": true, "pohl": true, "poker": true, "politie": true, "porn": true, "post": true, "pr": true, "praxi": true, "press": true, "prime": true, "pro": true, "prod": true, "productions": true, "prof": true, "progressive": true, "promo": true, "properties": true, "property": true, "protection": true, "pru": true, "prudential": true, "ps": true, "pt": true, "pub": true, "pw": true, "pwc": true, "py": true, "qa": true, "qpon": true, "quebec": true, "quest": true, "racing": true, "radio": true, "re": true, "read": true, "realestate": true, "realtor": true, "realty": true, "recipes": true, "red": true, "redumbrella": true, "rehab": true, "reise": true, "reisen": true, "reit": true, "reliance": true, "ren": true, "rent": true, "rentals": true, "repair": true, "report": true, "republican": true, "rest": true, "restaurant": true, "review": true, "reviews": true, "rexroth": true, "rich": true, "richardli": true, "ricoh": true, "ril": true, "rio": true, "rip": true, "ro": true, "rocks": true, "rodeo": true, "rogers": true, "room": true, "rs": true, "rsvp": true, "ru": true, "rugby": true, "ruhr": true, "run": true, "rw": true, "rwe": true, "ryukyu": true, "sa": true, "saarland": true, "safe": true, "safety": true, "sakura": true, "sale": true, "salon": true, "samsclub": true, "samsung": true, "sandvik": true, "sandvikcoromant": true, "sanofi": true, "sap": true, "sarl": true, "sas": true, "save": true, "saxo": true, "sb": true, "sbi": true, "sbs": true, "sc": true, "scb": true, "schaeffler": true, "schmidt": true, "scholarships": true, "school": true, "schule": true, "schwarz": true, "science": true, "scot": true, "sd": true, "se": true, "search": true, "seat": true, "secure": true, "security": true, "seek": true, "select": true, "sener": true, "services": true, "seven": true, "sew": true, "sex": true, "sexy": true, "sfr": true, "sg": true, "sh": true, "shangrila": true, "sharp": true, "shell": true, "shia": true, "shiksha": true, "shoes": true, "shop": true, "shopping": true, "shouji": true, "show": true, "si": true, "silk": true, "sina": true, "singles": true, "site": true, "sj": true, "sk": true, "ski": true, "skin": true, "sky": true, "skype": true, "sl": true, "sling": true, "sm": true, "smart": true, "smile": true, "sn": true, "sncf": true, "so": true, "soccer": true, "social": true, "softbank": true, "software": true, "sohu": true, "solar": true, "solutions": true, "song": true, "sony": true, "soy": true, "spa": true, "space": true, "sport": true, "spot": true, "sr": true, "srl": true, "ss": true, "st": true, "stada": true, "staples": true, "star": true, "statebank": true, "statefarm": true, "stc": true, "stcgroup": true, "stockholm": true, "storage": true, "store": true, "stream": true, "studio": true, "study": true, "style": true, "su": true, "sucks": true, "supplies": true, "supply": true, "support": true, "surf": true, "surgery": true, "suzuki": true, "sv": true, "swatch": true, "swiss": true, "sx": true, "sy": true, "sydney": true, "systems": true, "sz": true, "tab": true, "taipei": true, "talk": true, "taobao": true, "target": true, "tatamotors": true, "tatar": true, "tattoo": true, "tax": true, "taxi": true, "tc": true, "tci": true, "td": true, "tdk": true, "team": true, "tech": true, "technology": true, "tel": true, "temasek": true, "tennis": true, "teva": true, "tf": true, "tg": true, "th": true, "thd": true, "theater": true, "theatre": true, "tiaa": true, "tickets": true, "tienda": true, "tips": true, "tires": true, "tirol": true, "tj": true, "tjmaxx": true, "tjx": true, "tk": true, "tkmaxx": true, "tl": true, "tm": true, "tmall": true, "tn": true, "to": true, "today": true, "tokyo": true, "tools": true, "top": true, "toray": true, "toshiba": true, "total": true, "tours": true, "town": true, "toyota": true, "toys": true, "tr": true, "trade": true, "trading": true, "training": true, "travel": true, "travelers": true, "travelersinsurance": true, "trust": true, "trv": true, "tt": true, "tube": true, "tui": true, "tunes": true, "tushu": true, "tv": true, "tvs": true, "tw": true, "tz": true, "ua": true, "ubank": true, "ubs": true, "ug": true, "uk": true, "unicom": true, "university": true, "uno": true, "uol": true, "ups": true, "us": true, "uy": true, "uz": true, "va": true, "vacations": true, "vana": true, "vanguard": true, "vc": true, "ve": true, "vegas": true, "ventures": true, "verisign": true, "versicherung": true, "vet": true, "vg": true, "vi": true, "viajes": true, "video": true, "vig": true, "viking": true, "villas": true, "vin": true, "vip": true, "virgin": true, "visa": true, "vision": true, "viva": true, "vivo": true, "vlaanderen": true, "vn": true, "vodka": true, "volvo": true, "vote": true, "voting": true, "voto": true, "voyage": true, "vu": true, "wales": true, "walmart": true, "walter": true, "wang": true, "wanggou": true, "watch": true, "watches": true, "weather": true, "weatherchannel": true, "webcam": true, "weber": true, "website": true, "wed": true, "wedding": true, "weibo": true, "weir": true, "wf": true, "whoswho": true, "wien": true, "wiki": true, "williamhill": true, "win": true, "windows": true, "wine": true, "winners": true, "wme": true, "woodside": true, "work": true, "works": true, "world": true, "wow": true, "ws": true, "wtc": true, "wtf": true, "xbox": true, "xerox": true, "xihuan": true, "xin": true, "xn--11b4c3d": true, "xn--1ck2e1b": true, "xn--1qqw23a": true, "xn--2scrj9c": true, "xn--30rr7y": true, "xn--3bst00m": true, "xn--3ds443g": true, "xn--3e0b707e": true, "xn--3hcrj9c": true, "xn--3pxu8k": true, "xn--42c2d9a": true, "xn--45br5cyl": true, "xn--45brj9c": true, "xn--45q11c": true, "xn--4dbrk0ce": true, "xn--4gbrim": true, "xn--54b7fta0cc": true, "xn--55qw42g": true, "xn--55qx5d": true, "xn--5su34j936bgsg": true, "xn--5tzm5g": true, "xn--6frz82g": true, "xn--6qq986b3xl": true, "xn--80adxhks": true, "xn--80ao21a": true, "xn--80aqecdr1a": true, "xn--80asehdb": true, "xn--80aswg": true, "xn--8y0a063a": true, "xn--90a3ac": true, "xn--90ae": true, "xn--90ais": true, "xn--9dbq2a": true, "xn--9et52u": true, "xn--9krt00a": true, "xn--b4w605ferd": true, "xn--bck1b9a5dre4c": true, "xn--c1avg": true, "xn--c2br7g": true, "xn--cck2b3b": true, "xn--cckwcxetd": true, "xn--cg4bki": true, "xn--clchc0ea0b2g2a9gcd": true, "xn--czr694b": true, "xn--czrs0t": true, "xn--czru2d": true, "xn--d1acj3b": true, "xn--d1alf": true, "xn--e1a4c": true, "xn--eckvdtc9d": true, "xn--efvy88h": true, "xn--fct429k": true, "xn--fhbei": true, "xn--fiq228c5hs": true, "xn--fiq64b": true, "xn--fiqs8s": true, "xn--fiqz9s": true, "xn--fjq720a": true, "xn--flw351e": true, "xn--fpcrj9c3d": true, "xn--fzc2c9e2c": true, "xn--fzys8d69uvgm": true, "xn--g2xx48c": true, "xn--gckr3f0f": true, "xn--gecrj9c": true, "xn--gk3at1e": true, "xn--h2breg3eve": true, "xn--h2brj9c": true, "xn--h2brj9c8c": true, "xn--hxt814e": true, "xn--i1b6b1a6a2e": true, "xn--imr513n": true, "xn--io0a7i": true, "xn--j1aef": true, "xn--j1amh": true, "xn--j6w193g": true, "xn--jlq480n2rg": true, "xn--jvr189m": true, "xn--kcrx77d1x4a": true, "xn--kprw13d": true, "xn--kpry57d": true, "xn--kput3i": true, "xn--l1acc": true, "xn--lgbbat1ad8j": true, "xn--mgb9awbf": true, "xn--mgba3a3ejt": true, "xn--mgba3a4f16a": true, "xn--mgba7c0bbn0a": true, "xn--mgbaam7a8h": true, "xn--mgbab2bd": true, "xn--mgbah1a3hjkrd": true, "xn--mgbai9azgqp6j": true, "xn--mgbayh7gpa": true, "xn--mgbbh1a": true, "xn--mgbbh1a71e": true, "xn--mgbc0a9azcg": true, "xn--mgbca7dzdo": true, "xn--mgbcpq6gpa1a": true, "xn--mgberp4a5d4ar": true, "xn--mgbgu82a": true, "xn--mgbi4ecexp": true, "xn--mgbpl2fh": true, "xn--mgbt3dhd": true, "xn--mgbtx2b": true, "xn--mgbx4cd0ab": true, "xn--mix891f": true, "xn--mk1bu44c": true, "xn--mxtq1m": true, "xn--ngbc5azd": true, "xn--ngbe9e0a": true, "xn--ngbrx": true, "xn--node": true, "xn--nqv7f": true, "xn--nqv7fs00ema": true, "xn--nyqy26a": true, "xn--o3cw4h": true, "xn--ogbpf8fl": true, "xn--otu796d": true, "xn--p1acf": true, "xn--p1ai": true, "xn--pgbs0dh": true, "xn--pssy2u": true, "xn--q7ce6a": true, "xn--q9jyb4c": true, "xn--qcka1pmc": true, "xn--qxa6a": true, "xn--qxam": true, "xn--rhqv96g": true, "xn--rovu88b": true, "xn--rvc1e0am3e": true, "xn--s9brj9c": true, "xn--ses554g": true, "xn--t60b56a": true, "xn--tckwe": true, "xn--tiq49xqyj": true, "xn--unup4y": true, "xn--vermgensberater-ctb": true, "xn--vermgensberatung-pwb": true, "xn--vhquv": true, "xn--vuq861b": true, "xn--w4r85el8fhu5dnra": true, "xn--w4rs40l": true, "xn--wgbh1c": true, "xn--wgbl6a": true, "xn--xhq521b": true, "xn--xkc2al3hye2a": true, "xn--xkc2dl3a5ee0h": true, "xn--y9a3aq": true, "xn--yfro4i67o": true, "xn--ygbi2ammx": true, "xn--zfr164b": true, "xxx": true, "xyz": true, "yachts": true, "yahoo": true, "yamaxun": true, "yandex": true, "ye": true, "yodobashi": true, "yoga": true, "yokohama": true, "you": true, "youtube": true, "yt": true, "yun": true, "za": true, "zappos": true, "zara": true, "zero": true, "zip": true, "zm": true, "zone": true, "zuerich": true, "zw": true}

/*
©    版权符号
®    注册商标符号
℗    录音版权符号
℠    服务标记符号
™    商标符号
*/
var comesyms string = "©®℗℠™" //Commerce Symbol
var mathsyms string = "=°±×÷‖‰′←↑→↓↔↕↖↗↘↙⇒⇔∀∂∈√∝∞∠∥∧∨∩∪∫∬∮∯∰∴∵∷∽≈≌≠≡≤≥≮≯⊂⊃⊆⊇⊕⊙⊥⌒〃＝￢￣"
var textre *regexp.Regexp = regexp.MustCompile("(?ism)^[" + enchars + digits + enpts4r + CnPuncts + mathsyms + chsps + tunits + comesyms + enchars + cnchars + "]+$")
var notextre *regexp.Regexp = regexp.MustCompile("(?ism)[^" + enchars + digits + enpts4r + CnPuncts + mathsyms + chsps + tunits + comesyms + enchars + cnchars + "]+")
var umre *regexp.Regexp = regexp.MustCompile("^[0-9]+$")
var ipv4re *regexp.Regexp = regexp.MustCompile("^[0-9]{1,3}[.][0-9]{1,3}[.][0-9]{1,3}[.][0-9]{1,3}$")
var linendre *regexp.Regexp = regexp.MustCompile("(?ism)[\r\n]+")
var enptsre *regexp.Regexp = regexp.MustCompile("(?ism)^[" + enpts4r + "]+$")
var cnenptsre *regexp.Regexp = regexp.MustCompile("(?ism)^[" + enpts4r + CnPuncts + "]+$")
var wordre *regexp.Regexp = regexp.MustCompile("(?ism)[" + enchars + digits + enchars + cnchars + "]([ _.][^" + enchars + digits + enchars + cnchars + "])*")
var logroot string
var logf *os.File
var httpscer = `-----BEGIN CERTIFICATE-----
MIIF3zCCBEegAwIBAgIQcfFUNB3nronOSXOjb9zBqjANBgkqhkiG9w0BAQwFADBZ
MQswCQYDVQQGEwJDTjElMCMGA1UEChMcVHJ1c3RBc2lhIFRlY2hub2xvZ2llcywg
SW5jLjEjMCEGA1UEAxMaVHJ1c3RBc2lhIFJTQSBEViBUTFMgQ0EgRzMwHhcNMjQw
NTEwMDAwMDAwWhcNMjQwODA4MjM1OTU5WjASMRAwDgYDVQQDEwdoNGdhLmNuMIIB
IjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAorhaaPKceG71DNKmrKpW0uW0
5ob+ciCRcGM1ScDm3l9TV0hSKnhz7cAnKVolVz9COE0l11LXvuAZVXy3D37cZfwc
4FS7XuRRsHxhbeIJgQP3DZQmDDve57KctZOF6fY4CTYFMIBDS6BIE9fST4t3Ubaf
4PclADP/w6qqH5Ibwiz1E05FONDKAyDxCq/ynFtv1cOXbot1OeiHCFmhqUuxJ7H7
qeAxaNz3CsBN3xqSHJhDeu4CjddajFgAl8Y0k7TL+n5Wc+1xfnRpe7NylkyDfXNG
UeOOwgiSNVY0t0aIIMJhPsIChdggPhU50aSVTuyR3w604S+0UrPbO+HSd3D8ZQID
AQABo4ICaDCCAmQwHwYDVR0jBBgwFoAUyPPFCRszol+mEquQ1gC2XPyNHAYwHQYD
VR0OBBYEFNfufRgckAYwkMxVtUs/loNhqDmjMA4GA1UdDwEB/wQEAwIFoDAMBgNV
HRMBAf8EAjAAMB0GA1UdJQQWMBQGCCsGAQUFBwMBBggrBgEFBQcDAjBJBgNVHSAE
QjBAMDQGCysGAQQBsjEBAgIxMCUwIwYIKwYBBQUHAgEWF2h0dHBzOi8vc2VjdGln
by5jb20vQ1BTMAgGBmeBDAECATB9BggrBgEFBQcBAQRxMG8wQgYIKwYBBQUHMAKG
Nmh0dHA6Ly9jcnQudHJ1c3QtcHJvdmlkZXIuY24vVHJ1c3RBc2lhUlNBRFZUTFND
QUczLmNydDApBggrBgEFBQcwAYYdaHR0cDovL29jc3AudHJ1c3QtcHJvdmlkZXIu
Y24wggEFBgorBgEEAdZ5AgQCBIH2BIHzAPEAdgB2/4g/Crb7lVHCYcz1h7o0tKTN
uyncaEIKn+ZnTFo6dAAAAY9gTKwOAAAEAwBHMEUCIQCrg8iUodZ/vN0G4Y4h0MzH
wrN/492W7eRSHD2PXTyJ9wIgPGFpv+TXmaoftOw0Sck9a9KFkQkhotnuAjZFCdWx
4FYAdwA/F0tP1yJHWJQdZRyEvg0S7ZA3fx+FauvBvyiF7PhkbgAAAY9gTKvyAAAE
AwBIMEYCIQDfHOP87JsynEJb1gdeJHtkJ8aui9w7GMCTBJVdxo9tZQIhAO1Pk4gy
cgNyt/eu3+zKzD0PxwjkUTAgubnf0TK3gsjqMBIGA1UdEQQLMAmCB2g0Z2EuY24w
DQYJKoZIhvcNAQEMBQADggGBAC6RHaYUU/Q48ehZZLB7fxJzAwhTdbQzKv6420uO
Ew28Pxno2jk0UQBt/QNxGOJ+13rF/TdcvHy3L+OqccTWyeZFNN1ZHRUbC7TmxpRc
CovltVO2tutNr53Ktaff78z8QUIWBKYNPqgVKd8V0rtx11ctVo8vlizK7nxgiEkp
bp4eEmc3QQOkEyAl6gSivVfpSeLwF3eOocBPaApQ/5BKabcv80ljrN7yCRTsAi56
scav4N8dn98yOEOLrXAeL3riZuLLGAFskPZzcsHV0R6hk7Y5HPeLHMW/YDvxSi5N
/7vyASth2u2Ype1SfGu5LsQ9ds7SAXfM/dS0Ey/PqZb+EKu6QncgvciCTImcGjxm
s9F5LzVDP/6vlo0JIp2iKJ/kx1b/SZG+TR49qqJwcaLJO0LyWUC3nQQDF0ArTlIH
cOsiXVFVwWnBlQxQ+FfVgD6EYYH/0Za4dZ+rVcTXQjIqKH1Jek81XUaPTBeJWGAy
i7oR8v2wyBusxjWA20P09z08Wg==
-----END CERTIFICATE-----
`

var httpskey = `-----BEGIN RSA PRIVATE KEY-----
MIIEogIBAAKCAQEAorhaaPKceG71DNKmrKpW0uW05ob+ciCRcGM1ScDm3l9TV0hS
Knhz7cAnKVolVz9COE0l11LXvuAZVXy3D37cZfwc4FS7XuRRsHxhbeIJgQP3DZQm
DDve57KctZOF6fY4CTYFMIBDS6BIE9fST4t3Ubaf4PclADP/w6qqH5Ibwiz1E05F
ONDKAyDxCq/ynFtv1cOXbot1OeiHCFmhqUuxJ7H7qeAxaNz3CsBN3xqSHJhDeu4C
jddajFgAl8Y0k7TL+n5Wc+1xfnRpe7NylkyDfXNGUeOOwgiSNVY0t0aIIMJhPsIC
hdggPhU50aSVTuyR3w604S+0UrPbO+HSd3D8ZQIDAQABAoIBACg6P0+2uuwjMj3L
Th1dtz1IQKLFON5qIsqQHDpxkCHlmyr23ClXwgFDAet9N8IMB4j3uaUz+9ZafKjf
vjn8eOxVmaX0DKZ296MT/No3iXX1zvvyZj2cB41sYMWbBP5EOrI8Qqgs7XYi1+7f
6kR0DDmNVpU9RE56jH6JEKnhay9jnPzsuVVs2FBb4tUGdLyc2/xF2uGChd887vKU
wEzj3vDWxg2h7AK967Sbq0g7O/N8Z1Jm46fs6WRNe36l34w5jHhJ0OE+LyfJ6cGn
84LbQHLEIpBIuQtrOh+18p6vPoS59oKobgOTo6mX25T5H3eo1A4hLZ8ByjtjVzM2
9Md86gECgYEAz4kT17EuqIh/kfcY8OsgHlMw0fj4xjmfZ6kY7nR1fpLwz91j5Rkc
RU3qOaLTkWVRmIBSVA9oRF/yIWWkEy7t11w4jI3nSfN07Vym8FAmmu5RfLJVdoxb
jlY+/aw3CIxCPk6dldM9Z+gipT6pb0SFY+1oqvyFrrj8NKioDk1GIkECgYEAyLge
E+AU8QP/NSi+AYyMnlB0496Xt8o8Md3JvWM5bXFNf0hEZshf/PCTt/ZF3L4YpN4B
f85oPW8wT7GG70Xaoctk9d7Vc3L23W18vME42TNijHf4YSSDHo871dwqsBaQE1E8
x0Qh8/KJzeq52pi6vLPJLtT3vahrKrjL+/8pySUCgYALdDRNJjE+CfKIesu8mC14
nvzFyejo/8slbHa8yl6lsrRptH1L6pvd01QHBE6K6r2bHhHtI8CMbYMuhq6MhH2J
8kQItdg7A53Db+aiwrmuuVJ0AF+pIEv5ShdF5thOt3b8e1hFKZhtAKnQ1umBA5Yd
EsBBF5jFMN5yhZBo4ajqQQKBgCUAE8NULmgTdYsmHIiKkS1p5XJQCSW/KQOEP/ki
fmaXWVLaTomn7FHjQ0fJJS3A+SgDKMGXmg2hHoXCUv5uoRPsO4s7bZufmLROx4zA
Dau0VjlQsD+wDF+oxb3xnQjiz+JPumV9QMkIb7C+0U3jk6DPf4mbhqO2lTLF6Axn
CBvlAoGAdiuy26VlwhPHI1GfZbcSL6MjJkhjUECQCF/PDzKPIUVuAJIG59+zgcrE
HPkQJ2Z9rJAs6JLnLlqPu4/6RFV0tYYodbEafUUlP4AtkUxCX/uvL4PT1KdcG2dN
x8GzkCW69lk16Qi2Lw8TRo37d98QMJ7qRwo3YrFqTUCjGDMVQQQ=
-----END RSA PRIVATE KEY-----
`

//go:embed walogwords.txt.flate
var wordsz []byte

var svgs = []string{
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M222-255q63-40 124.5-60.5T480-336q72 0 134 20.5T739-255q44-54 62.5-109T820-480q0-145-97.5-242.5T480-820q-145 0-242.5 97.5T140-480q0 61 19 116t63 109Zm257.814-195Q422-450 382.5-489.686q-39.5-39.686-39.5-97.5t39.686-97.314q39.686-39.5 97.5-39.5t97.314 39.686q39.5 39.686 39.5 97.5T577.314-489.5q-39.686 39.5-97.5 39.5Zm-.219 370q-83.146 0-156.275-31.5t-127.225-86Q142-252 111-324.841 80-397.681 80-480.5q0-82.819 31.5-155.659Q143-709 197.5-763t127.341-85.5Q397.681-880 480.5-880q82.819 0 155.659 31.5Q709-817 763-763t85.5 127Q880-563 880-480.266q0 82.734-31.5 155.5T763-197.5q-54 54.5-127.129 86T479.595-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M200-521v-40q0-72 33-131t87-97l-75-75 36-36 84.5 84q25.847-12 55.174-18.5Q450-841 480-841t59.5 6.5Q569-828 595-816l84-84 36 36-75 75q54 38 87 97.242 33 59.243 33 130.931V-521H200Zm400-80q17 0 28.5-11.5T640-641q0-17-11.5-28.5T600-681q-17 0-28.5 11.5T560-641q0 17 11.5 28.5T600-601Zm-240 0q17 0 28.5-11.5T400-641q0-17-11.5-28.5T360-681q-17 0-28.5 11.5T320-641q0 17 11.5 28.5T360-601ZM480-40q-117 0-198.5-81.5T200-320v-161h560v161q0 117-81.5 198.5T480-40Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-410h60v-120h120v-60H510v-120h-60v120H330v60h120v120Zm30 330Q319-217 239.5-334.5T160-552q0-150 96.5-239T480-880q127 0 223.5 89T800-552q0 100-79.5 217.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-410h60v-120h120v-60H510v-120h-60v120H330v60h120v120Zm30 251q133-121 196.5-219.5T740-552q0-117.79-75.292-192.895Q589.417-820 480-820t-184.708 75.105Q220-669.79 220-552q0 75 65 173.5T480-159Zm0 79Q319-217 239.5-334.5T160-552q0-150 96.5-239T480-880q127 0 223.5 89T800-552q0 100-79.5 217.5T480-80Zm0-480Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-120q-100 0-170-70t-70-170q0-93 60.5-160T450-598v-242h60v242q90 11 150 78t60 160q0 100-70 170t-170 70Zm0-60q68 0 117-43t60-107H303q11 64 60.5 107T480-180ZM302-390h356q-11-65-60.5-107.5T480-540q-67 0-117 42.5T302-390Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M720-610q-45 0-77.5-32.5T610-720q0-46 32.5-78t77.5-32q46 0 78 32t32 78q0 45-32 77.5T720-610ZM480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q36 0 71 6t67 18q-32 24-50 60t-18 76q0 70 50 120t120 50q40 0 76-18t60-50q12 32 18 67t6 71q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-480Zm-400 0q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q36 0 71 6t67 18q-14 10-25 22.5T574-807q-23-7-46-10t-48-3q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140q142 0 241-99.5T820-480q0-25-3-48t-10-46q14-8 26.5-19t22.5-25q12 32 18 67t6 71q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480Zm640-130q-45 0-77.5-32.5T610-720q0-46 32.5-78t77.5-32q46 0 78 32t32 78q0 45-32 77.5T720-610Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m274-450 248 248-42 42-320-320 320-320 42 42-248 248h526v60H274Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-332 146-146-42-42-74 74v-182h-60v182l-74-74-42 42 146 146Zm0 252q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-332 146-146-42-42-74 74v-182h-60v182l-74-74-42 42 146 146Zm0 252q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-334 42-42-74-74h182v-60H448l74-74-42-42-146 146 146 146Zm0 254q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-334 42-42-74-74h182v-60H448l74-74-42-42-146 146 146 146Zm0 254q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-334 146-146-146-146-42 42 74 74H330v60h182l-74 74 42 42Zm0 254q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-334 146-146-146-146-42 42 74 74H330v60h182l-74 74 42 42Zm0 254q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-332h60v-182l74 74 42-42-146-146-146 146 42 42 74-74v182Zm30 252q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-332h60v-182l74 74 42-42-146-146-146 146 42 42 74-74v182Zm30 252q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M686-450H160v-60h526L438-758l42-42 320 320-320 320-42-42 248-248Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M686-450H160v-60h526L438-758l42-42 320 320-320 320-42-42 248-248Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M718-246 306-658v378h-60v-480h480v60H348l412 412-42 42Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M718-246 306-658v378h-60v-480h480v60H348l412 412-42 42Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M400-240 160-480l241-241 43 42-169 169h526v60H275l168 168-43 42Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M266-293 80-479l186-186 42 43-113 112h569L651-622l43-43 185 186-186 186-43-43 114-113H194l114 113-42 43Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M266-293 80-479l186-186 42 43-113 112h569L651-622l43-43 185 186-186 186-43-43 114-113H194l114 113-42 43Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-160H251q-88 0-149.5-61.5T40-371q0-78 50-137t127-71q20-97 94-158.5T482-799q112 0 189 81.5T748-522v24q72-2 122 46.5T920-329q0 69-50 119t-119 50H510v-318l83 83 43-43-156-156-156 156 43 43 83-83v318Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M250-160q-86 0-148-62T40-370q0-78 49.5-137.5T217-579q20-97 94-158.5T482-799q113 0 189.5 81.5T748-522v24q72-2 122 46.5T920-329q0 69-50 119t-119 50H510q-24 0-42-18t-18-42v-258l-83 83-43-43 156-156 156 156-43 43-83-83v258h241q45 0 77-32t32-77q0-45-32-77t-77-32h-63v-84q0-89-60.5-153T478-739q-89 0-150 64t-61 153h-19q-62 0-105 43.5T100-371q0 62 43.929 106.5Q187.857-220 250-220h140v60H250Zm230-290Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M280-80q-33 0-56.5-23.5T200-160v-400q0-33 23.5-56.5T280-640h400q33 0 56.5 23.5T760-560v400q0 33-23.5 56.5T680-80H280Zm170-78h60v-40h-60v40Zm0-70h60q0-29 15.5-53t34.5-46.5 34.5-46.5q15.5-24 15.5-54 0-54-37.5-92T480-558q-54 0-92 38t-38 92q0 30 15.5 54t34.5 46.5 34.5 46.5q15.5 24 15.5 53ZM240-710q0-23 13.5-36.5T290-760h380q23 0 36.5 13.5T720-710H240Zm40-120q0-23 13.5-36.5T330-880h300q23 0 36.5 13.5T680-830H280Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M280-80q-33 0-56.5-23.5T200-160v-400q0-33 23.5-56.5T280-640h400q33 0 56.5 23.5T760-560v400q0 33-23.5 56.5T680-80H280Zm170-78h60v-40h-60v40Zm0-70h60q0-29 15.5-53t34.5-46.5 34.5-46.5q15.5-24 15.5-54 0-54-37.5-92T480-558q-54 0-92 38t-38 92q0 30 15.5 54t34.5 46.5 34.5 46.5q15.5 24 15.5 53ZM240-710q0-23 13.5-36.5T290-760h380q23 0 36.5 13.5T720-710H240Zm40-120q0-23 13.5-36.5T330-880h300q23 0 36.5 13.5T680-830H280Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M310-80q-12.75 0-21.375-8.625T280-110v-676q0-12.75 8.625-21.375T310-816h90v-64h160v64h90q12.75 0 21.375 8.625T680-786v676q0 12.75-8.625 21.375T650-80H310Zm30-60h280v-616H340v616Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M310-80q-12.75 0-21.375-8.625T280-110v-676q0-12.75 8.625-21.375T310-816h90v-64h160v64h90q12.75 0 21.375 8.625T680-786v676q0 12.75-8.625 21.375T650-80H310Zm150-168 100-240h-60v-160L400-408h60v160Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m460-248 100-240h-60v-160L400-408h60v160ZM310-80q-12.75 0-21.375-8.625T280-110v-676q0-12.75 8.625-21.375T310-816h90v-64h160v64h90q12.75 0 21.375 8.625T680-786v676q0 12.75-8.625 21.375T650-80H310Zm30-60h280v-616H340v616Zm0 0h280-280Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M150-120q-45.833 0-77.917-32.083Q40-184.167 40-230v-500q0-45.833 32.083-77.917Q104.167-840 150-840h330q45.833 0 77.917 32.083Q590-775.833 590-730v282h60q28.875 0 49.438 20.562Q720-406.875 720-378v128q0 13 8.5 21.5T750-220q13 0 21.5-8.5T780-250v-290q-32 0-56-19.5T700-610v-110h40v-80h40v80h60v-80h40v80h40v110q0 31-24 50.5T840-540v286q0 37.8-26.141 63.9t-64 26.1Q712-164 686-190.1T660-254v-138h-70v182q0-63-43.5-106.5T440-360H250q-37.8 0-63.9 26.141t-26.1 64Q160-232 186.1-206t63.9 26h190q12.75 0 21.375-8.675 8.625-8.676 8.625-21.5 0-12.825-8.625-21.325T440-240H250q-13 0-21.5-8.5T220-270q0-13 8.5-21.5T250-300h190q38 0 64 26t26 64q0 38-26 64t-64 26H150Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M150-120q-45.833 0-77.917-32.083Q40-184.167 40-230v-500q0-45.833 32.083-77.917Q104.167-840 150-840h330q45.833 0 77.917 32.083Q590-775.833 590-730v282h60q28.875 0 49.438 20.562Q720-406.875 720-378v128q0 13 8.5 21.5T750-220q13 0 21.5-8.5T780-250v-290q-32 0-56-19.5T700-610v-110h40v-80h40v80h60v-80h40v80h40v110q0 31-24 50.5T840-540v286q0 37.8-26.141 63.9t-64 26.1Q712-164 686-190.1T660-254v-138h-70v122q0 63-43.5 106.5T440-120H150Zm0-60h290q38 0 64-26t26-64q0-38-26-64t-64-26H250q-13 0-21.5 8.5T220-330q0 13 8.5 21.5T250-300h190q12.75 0 21.375 8.675 8.625 8.676 8.625 21.5 0 12.825-8.625 21.325T440-240H250q-37.8 0-63.9-26.141t-26.1-64Q160-368 186.1-394t63.9-26h190q23.71 0 46.855 8Q510-404 530-390v-340q0-21.25-14.375-35.625T480-780H150q-21.25 0-35.625 14.375T100-730v500q0 21.25 14.375 35.625T150-180Zm0 0h290-340 50Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M397-524q16.575 0 27.788-11.213Q436-546.425 436-563t-11.212-27.787Q413.575-602 397-602q-16.575 0-27.788 11.213Q358-579.575 358-563t11.212 27.787Q380.425-524 397-524Zm0 167q16.575 0 27.788-11.212Q436-379.425 436-396q0-16.575-11.212-27.788Q413.575-435 397-435q-16.575 0-27.788 11.212Q358-412.575 358-396q0 16.575 11.212 27.788Q380.425-357 397-357ZM268-539q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm128.571 296q9.429 0 16.929-7.2 7.5-7.2 7.5-16.8 0-9.6-7.286-16.8-7.285-7.2-17-7.2Q387-291 380-283.8q-7 7.2-7 16.8 0 9.6 7.071 16.8 7.072 7.2 16.5 7.2ZM268-372q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm129-296q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm167 144q16.575 0 27.787-11.213Q603-546.425 603-563t-11.213-27.787Q580.575-602 564-602t-27.787 11.213Q525-579.575 525-563t11.213 27.787Q547.425-524 564-524Zm0-144q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm129 296q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm0-167q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm84-163q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm0-114q16.575 0 27.787-11.212Q603-379.425 603-396q0-16.575-11.213-27.788Q580.575-435 564-435t-27.787 11.212Q525-412.575 525-396q0 16.575 11.213 27.788Q547.425-357 564-357Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M397-524q16.575 0 27.788-11.213Q436-546.425 436-563t-11.212-27.787Q413.575-602 397-602q-16.575 0-27.788 11.213Q358-579.575 358-563t11.212 27.787Q380.425-524 397-524Zm0 167q16.575 0 27.788-11.212Q436-379.425 436-396q0-16.575-11.212-27.788Q413.575-435 397-435q-16.575 0-27.788 11.212Q358-412.575 358-396q0 16.575 11.212 27.788Q380.425-357 397-357ZM268-539q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm128.571 296q9.429 0 16.929-7.2 7.5-7.2 7.5-16.8 0-9.6-7.286-16.8-7.285-7.2-17-7.2Q387-291 380-283.8q-7 7.2-7 16.8 0 9.6 7.071 16.8 7.072 7.2 16.5 7.2ZM268-372q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm129-296q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm167 144q16.575 0 27.787-11.213Q603-546.425 603-563t-11.213-27.787Q580.575-602 564-602t-27.787 11.213Q525-579.575 525-563t11.213 27.787Q547.425-524 564-524Zm0-144q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm129 296q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm0-167q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm.5-60q140.5 0 240-99.5T820-480q0-141-99.5-240.5t-240-99.5Q340-820 240-720.5T140-480q0 141 100 240.5T480.5-140ZM564-243q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm0-114q16.575 0 27.787-11.212Q603-379.425 603-396q0-16.575-11.213-27.788Q580.575-435 564-435t-27.787 11.212Q525-412.575 525-396q0 16.575 11.213 27.788Q547.425-357 564-357Zm-84-123Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M80 0v-121h800V0H80Zm82-227v-133l373-373 133 133-373 373H162Zm550-417L579-777l84-84q11-13 25-13.5t28 13.5l78 78q13 13 13 27.5T796-728l-84 84Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M80 0v-121h800V0H80Zm82-227v-133l373-373 133 133-373 373H162Zm60-60h45l315-315-45-45-315 315v45Zm490-357L579-777l84-84q11-13 25-13.5t28 13.5l78 78q13 13 13 27.5T796-728l-84 84ZM222-287Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M382-880q81 0 152 30.5t124.5 84Q712-712 742.5-639T773-481q0 85-31 158.5T658-195q-53 54-124.5 84.5T381-80q-54 0-106-13t-87-33q88-66 136.5-158T373-479q0-104-49-197T187-833q35-20 87.5-33.5T382-880Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M374-820q-20 0-41 2t-32 5q64 72 98 157t34 176q0 91-34 176.5T302-148q11 3 31 5.5t43 2.5q140.066 0 238.533-98Q713-336 713-480t-99.5-242Q514-820 374-820Zm8-60q80.825 0 151.913 30.5Q605-819 658.5-765.5t84 126.5Q773-566 773-481t-30.947 158.287q-30.948 73.288-84 127.5Q605-141 533.594-110.5 462.188-80 381-80q-54.377 0-106.188-13Q223-106 188-126q88-66 136.5-158T373-479.5Q373-583 324-676T187-833q35-20 87.468-33.5Q326.935-880 382-880Zm51 401Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M481-29 346-160H160v-186L26-480l134-134v-186h186l135-134 133 134h186v186l134 134-134 134v186H614L481-29Zm0-191q107.917 0 183.458-76.125Q740-372.25 740-481q0-107.917-75.542-183.458Q588.917-740 481-740q-108.75 0-184.875 75.542Q220-588.917 220-481q0 108.75 76.125 184.875T481-220Zm-.5-60q-83.5 0-142-58.5t-58.5-142q0-83.5 58.5-141.5t142-58q83.5 0 141.5 58t58 141.5q0 83.5-58 142T480.5-280Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M481-29 346-160H160v-186L26-480l134-134v-186h186l135-134 133 134h186v186l134 134-134 134v186H614L481-29Zm0-191q107.917 0 183.458-76.125Q740-372.25 740-481q0-107.917-75.542-183.458Q588.917-740 481-740q-108.75 0-184.875 75.542Q220-588.917 220-481q0 108.75 76.125 184.875T481-220Zm-.5-60q-83.5 0-142-58.5t-58.5-142q0-83.5 58.5-141.5t142-58q83.5 0 141.5 58t58 141.5q0 83.5-58 142T480.5-280Zm.5 167 107.917-107H740v-151l109-109-109-109v-151H589L481-849 371-740H220v151L111-480l109 109v151h150l111 107Zm-1-368Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-120q-66 0-125-23t-107-63l-78 78-42-42 78-78q-40-48-63-107t-23-125q0-150 105.5-255T480-840h360v360q0 149-105 254.5T480-120Zm-53-165 207-185q10-9 6-21.5T622-506l-162-16 97-133q4-5 3.5-10.5T556-676q-5-5-11.5-5t-11.5 5L327-491q-10 9-6 21.5t18 14.5l162 16-98 133q-3 5-3 10.5t5 10.5q5 5 11 5t11-5Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-120q-66 0-125-23t-107-63l-78 78-42-42 78-78q-40-48-63-107t-23-125q0-150 105.5-255T480-840h360v360q0 149-105 254.5T480-120Zm0-60q125 0 212.5-87.5T780-480v-300H480q-125 0-212.5 87.5T180-480q0 125 87.5 212.5T480-180Zm-53-105 207-185q10-9 6-21.5T622-506l-162-16 97-133q4-5 3.5-10.5T556-676q-5-5-11.5-5t-11.5 5L327-491q-10 9-6 21.5t18 14.5l162 16-98 133q-3 5-3 10.5t5 10.5q5 5 11 5t11-5Zm53-195Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-351 173-173-43-42-130 130-130-130-43 42 173 173Zm0 271q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-351 173-173-43-42-130 130-130-130-43 42 173 173Zm0 271q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M524-480 394-350l42 43 173-173-173-173-42 43 130 130ZM480-80q-83 0-156-31.5t-127-86Q143-252 111.5-325T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 155.5 31.5t127 85.5q54.5 54 86 127T880-480q0 82-31.5 155t-86 127.5q-54.5 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M524-480 394-350l42 43 173-173-173-173-42 43 130 130ZM480-80q-83 0-156-31.5t-127-86Q143-252 111.5-325T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 155.5 31.5t127 85.5q54.5 54 86 127T880-480q0 82-31.5 155t-86 127.5q-54.5 54.5-127 86T480-80Zm0-60q141 0 240.5-99.5T820-480q0-142-99.5-241T480-820q-142 0-241 99t-99 241q0 141 99 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-524 130 130 43-42-173-173-173 173 43 42 130-130Zm0 444q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-155.5t85.5-127q54-54.5 127-86T480-880q83 0 155.5 31.5t127 86q54.5 54.5 86 127T880-480q0 83-31.5 156t-86 127q-54.5 54-127 85.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m350-394 130-130 130 130 43-42-173-173-173 173 43 42ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-155.5t85.5-127q54-54.5 127-86T480-880q83 0 155.5 31.5t127 86q54.5 54.5 86 127T880-480q0 83-31.5 156t-86 127q-54.5 54-127 85.5T480-80Zm0-60q141 0 240.5-99T820-480q0-141-99.5-240.5T480-820q-142 0-241 99.5T140-480q0 142 99 241t241 99Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m263-263 290-143 143-290-290 143-143 290Zm217-177q-17 0-28.5-11.5T440-480q0-17 11.5-28.5T480-520q17 0 28.5 11.5T520-480q0 17-11.5 28.5T480-440Zm0 360q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M180-120q-24 0-42-18t-18-42v-600q0-24 18-42t42-18h600q24 0 42 18t18 42v600q0 24-18 42t-42 18H180Zm0-60h600v-600L180-180Zm414-48v-88h-88v-50h88v-88h50v88h88v50h-88v88h-50ZM228-638h202v-50H228v50Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M354-120H180q-24 0-42-18.5T120-183v-176q44-5 75.5-34.5T227-466q0-43-31.5-72.5T120-573v-176q0-23 18-41.5t42-18.5h176q11-40 38-65.5t67-25.5q39 0 70 25.5t42 65.5h176q23 0 41.5 18.5T809-749v176q40 11 65.5 42t25.5 70q0 40-25.5 67T809-356v176q0 24-18.5 42T749-120H575q-5-48-38-77.5T461-227q-38 0-70 29.5T354-120Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M356-120H180q-24 0-42-18t-18-42v-176q44-5 75.5-34.5T227-463q0-43-31.5-72.5T120-570v-176q0-24 18-42t42-18h177q11-40 39.5-67t68.5-27q40 0 68.5 27t39.5 67h173q24 0 42 18t18 42v173q40 11 65.5 41.5T897-461q0 40-25.5 67T806-356v176q0 24-18 42t-42 18H570q-5-48-35.5-77.5T463-227q-41 0-71.5 29.5T356-120Zm-176-60h130q25-61 69.888-84 44.888-23 83-23T546-264q45 23 70 84h130v-235h45q20 0 33-13t13-33q0-20-13-33t-33-13h-45v-239H511v-48q0-20-13-33t-33-13q-20 0-33 13t-13 33v48H180v130q48.15 17.817 77.575 59.686Q287-514.445 287-462.777 287-412 257.5-370T180-310v130Zm329-330Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m813-61-59-59H570q-5-48-35.5-77.5T463-227q-41 0-71.5 29.5T356-120H180q-24 0-42-18t-18-42v-176q48-5 77.5-35.5T227-463q0-41-29.5-71.5T120-570v-184l-59-59 43-43 752 752-43 43Zm-7-179L240-806h117q11-40 39.5-67t68.5-27q40 0 68.5 27t39.5 67h173q24 0 42 18t18 42v173q40 11 65.5 41.5T897-461q0 40-25.5 67T806-356v116Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M353.775-383Q331-383 315.5-398.725q-15.5-15.726-15.5-38.5Q300-460 315.725-475.5q15.726-15.5 38.5-15.5Q377-491 392.5-475.275q15.5 15.726 15.5 38.5Q408-414 392.275-398.5q-15.726 15.5-38.5 15.5Zm253 0Q584-383 568.5-398.725q-15.5-15.726-15.5-38.5Q553-460 568.725-475.5q15.726-15.5 38.5-15.5Q630-491 645.5-475.275q15.5 15.726 15.5 38.5Q661-414 645.275-398.5q-15.726 15.5-38.5 15.5ZM480-140q142.375 0 241.188-98.948Q820-337.895 820-480.465 820-506 816-531q-4-25-10-46-20 5-43.262 7-23.261 2-48.738 2-97.115 0-183.557-40Q444-648 383-722q-34 81-97.5 141.5T140-487v7q0 142.375 98.812 241.188Q337.625-140 480-140Zm0 60q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M353.775-383Q331-383 315.5-398.725q-15.5-15.726-15.5-38.5Q300-460 315.725-475.5q15.726-15.5 38.5-15.5Q377-491 392.5-475.275q15.5 15.726 15.5 38.5Q408-414 392.275-398.5q-15.726 15.5-38.5 15.5Zm253 0Q584-383 568.5-398.725q-15.5-15.726-15.5-38.5Q553-460 568.725-475.5q15.726-15.5 38.5-15.5Q630-491 645.5-475.275q15.5 15.726 15.5 38.5Q661-414 645.275-398.5q-15.726 15.5-38.5 15.5ZM480-140q142.375 0 241.188-98.948Q820-337.895 820-480.465 820-506 816-531q-4-25-10-46-20 5-43.262 7-23.261 2-48.738 2-97.115 0-183.557-40Q444-648 383-722q-34 81-97.5 141.5T140-487v7q0 142.375 98.812 241.188Q337.625-140 480-140Zm0 60q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm-92-727q88 103 162.5 141T714-628q24 0 38-1t31-6q-45-81-122.5-133T480-820q-27 0-51 4t-41 9ZM149-558q48-18 109.5-81.5T346-793q-87 39-131.5 99.5T149-558Zm239-249Zm-42 14Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-40q23 0 46-3t46-8q86 67 192.5 46.5T927-119q44-74 30-158t-78-142v-3q64-57 77.5-141T927-721q-37-63-101.5-94.5T689-838q-32-57-87.5-89.5T480-960q-66 0-121.5 32.5T271-838q-72-9-136.5 22.5T33-721q-43 74-29.5 158T81-422v3Q17-361 3-277t30 158Q89-25 195.5-4.5T388.414-51Q411-46 434-43t46 3Zm0-60q-142.375 0-241.188-98.812Q140-297.625 140-440q0-124 77-216.5T411-773q-1 6-1 11.5v11.5q0 97.837 68.582 166.418Q547.163-515 645-515q45 0 83-14.5t67-39.5q12 30 18.5 62.5T820-440q0 142.375-98.812 241.188Q622.375-100 480-100ZM353.775-343Q331-343 315.5-358.725q-15.5-15.726-15.5-38.5Q300-420 315.725-435.5q15.726-15.5 38.5-15.5Q377-451 392.5-435.275q15.5 15.726 15.5 38.5Q408-374 392.275-358.5q-15.726 15.5-38.5 15.5Zm253 0Q584-343 568.5-358.725q-15.5-15.726-15.5-38.5Q553-420 568.725-435.5q15.726-15.5 38.5-15.5Q630-451 645.5-435.275q15.5 15.726 15.5 38.5Q661-374 645.275-358.5q-15.726 15.5-38.5 15.5Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M479.736-220Q622-220 721-319.344T820-560q0-39.102-8.5-75.051Q803-671 788-704q-28 21-60.609 32.5Q694.783-660 660-660q-55 0-101.5-28T480-761q-32 45-78.5 73T300-660q-34.783 0-67.391-11.5Q200-683 172-704q-15 33-23.5 69.5T140-560q0 141.312 99.267 240.656Q338.533-220 479.736-220ZM354.225-463Q377-463 392.5-478.725q15.5-15.726 15.5-38.5Q408-540 392.275-555.5q-15.726-15.5-38.5-15.5Q331-571 315.5-555.275q-15.5 15.726-15.5 38.5Q300-494 315.725-478.5q15.726 15.5 38.5 15.5Zm253 0Q630-463 645.5-478.725q15.5-15.726 15.5-38.5Q661-540 645.275-555.5q-15.726-15.5-38.5-15.5Q584-571 568.5-555.275q-15.5 15.726-15.5 38.5Q553-494 568.725-478.5q15.726 15.5 38.5 15.5ZM66-80q-26.145 0-44.072-19.5Q4-119 6-145l38-417q8-84 45.5-157t96-126.5q58.5-53.5 134-84T480-960q85 0 160.5 30.5t134 84Q833-792 870.5-719T916-562l38 417q2 26-15.928 45.5Q920.145-80 894-80H66Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-720q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-160 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm280 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-320 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm160 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-120 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-240 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm160 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-480 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40-40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80-80q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40-40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 80q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6ZM353.775-383Q331-383 315.5-398.725q-15.5-15.726-15.5-38.5Q300-460 315.725-475.5q15.726-15.5 38.5-15.5Q377-491 392.5-475.275q15.5 15.726 15.5 38.5Q408-414 392.275-398.5q-15.726 15.5-38.5 15.5Zm253 0Q584-383 568.5-398.725q-15.5-15.726-15.5-38.5Q553-460 568.725-475.5q15.726-15.5 38.5-15.5Q630-491 645.5-475.275q15.5 15.726 15.5 38.5Q661-414 645.275-398.5q-15.726 15.5-38.5 15.5ZM480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm-.264-60Q622-140 721-239.267q99-99.266 99-240.469Q820-622 721.188-721 622.375-820 480-820q-141.312 0-240.656 98.812Q140-622.375 140-480q0 141.312 99.267 240.656Q338.533-140 479.736-140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm-.264-60Q622-140 721-239.5T820-480v-12q-73 0-116-39.5T635-622q-7-14-18.717-21-11.716-7-25.283-7H370q-14.71 0-26.355 7T325-622q-26 52-69 91.5T140-491v11q0 141 99.267 240.5Q338.533-140 479.736-140ZM353.775-383Q331-383 315.5-398.725q-15.5-15.726-15.5-38.5Q300-460 315.725-475.5q15.726-15.5 38.5-15.5Q377-491 392.5-475.275q15.5 15.726 15.5 38.5Q408-414 392.275-398.5q-15.726 15.5-38.5 15.5Zm253 0Q584-383 568.5-398.725q-15.5-15.726-15.5-38.5Q553-460 568.725-475.5q15.726-15.5 38.5-15.5Q630-491 645.5-475.275q15.5 15.726 15.5 38.5Q661-414 645.275-398.5q-15.726 15.5-38.5 15.5Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M390-40q-51 0-90.5-30.5T246-149q-6-23-25.5-37T178-200q-16 0-30 6.5T124-175l-61-51q21-26 51-40t64-14q51 0 91 30.5t54 78.5q6 23 25 37t42 14q20 0 36-9.5t25-26.5L175-538q-17-24-14.5-53.5T184-642l263-256q11-11 25-16.5t28-5.5q14 0 28 5.5t25 16.5l263 256q21 20 23.5 50T825-538L520-116q-20 35-54 55.5T390-40Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m500-225 260-360-260-253-260 253 260 360ZM390-40q-51 0-90.5-30.5T246-149q-6-23-25.5-37T178-200q-16 0-30 6.5T124-175l-61-51q21-26 51-40t64-14q51 0 91 30.5t54 78.5q6 23 25 37t42 14q20 0 36-9.5t25-26.5L175-538q-17-24-14.5-53.5T184-642l263-256q11-11 25-16.5t28-5.5q14 0 28 5.5t25 16.5l263 256q21 20 23.5 50T825-538L520-116q-20 35-54 55.5T390-40Zm110-492Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M485-338h110q24 0 42-18t18-42v-112q0-24-18-42t-42-18H485v-113h127v-60H485q-24 0-42 18t-18 42v285q0 24 18 42t42 18Zm0-172h110v112H485v-112ZM260-200q-24 0-42-18t-18-42v-560q0-24 18-42t42-18h560q24 0 42 18t18 42v560q0 24-18 42t-42 18H260ZM140-80q-24 0-42-18t-18-42v-620h60v620h620v60H140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M440-160q-17 0-28.5-11.5T400-200v-240L161-745q-14-17-4-36t31-19h584q21 0 31 19t-4 36L560-440v240q0 17-11.5 28.5T520-160h-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M580-465 245-800h527q21 0 31 19t-4 36L580-465ZM813-61 560-314v114q0 17-11.5 28.5T520-160h-80q-17 0-28.5-11.5T400-200v-274L61-813l43-43 752 752-43 43Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M780-120H180q-24 0-42-18t-18-42v-600q0-24 18-42t42-18h600q24 0 42 18t18 42v600q0 24-18 42t-42 18Zm-600-60h300v-342l300 342v-600H480v258L180-180Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M780-120H180q-24 0-42-18t-18-42v-600q0-24 18-42t42-18h600q24 0 42 18t18 42v600q0 24-18 42t-42 18Zm-600-60h300v-342l300 342v-600H480v258L180-180Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M251-160q-88 0-149.5-61.5T40-371q0-75 52.5-127.5T220-551q75 0 127.5 48T400-380h60q0-83-61.5-153T225-611q25-82 97-135.5T481-800q112 0 189.5 82.5T748-522v24q74 0 123 48t49 121q0 69-50 119t-119 50H251Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M251-160q-88 0-149.5-61.5T40-371q0-81 50.5-137.5T217-579q18-94 92.5-157.5T481-800q111 0 189 81.5T748-522v24q75 0 123.5 48.5T920-329q0 69-50 119t-119 50H251Zm0-60h500q45 0 77-32t32-77q0-45-32-77t-77-32h-63v-84q0-88-59.5-153T481-740q-70 0-129 43.5T275-580q80 11 132 64t52 136h-60q0-63-44-102.5T248-522q-63 0-105.5 44T100-371q0 63 44 107t107 44Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M140-80q-24 0-42-18t-18-42v-599.125q0-23.948 18-41.912Q116-799 140-799h180l160-161 160 160.667h180q24 0 42 18.098 18 18.097 18 42.235v599q0 24-18 42t-42 18H140Zm0-60h680v-599H140v599Zm100-100v-399h480v399H240Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M140-80q-24 0-42-18t-18-42v-600q0-24 18-42t42-18h180l160-160 160 160h180q24 0 42 18t18 42v600q0 24-18 42t-42 18H140Zm0-60h680v-600H140v600Zm100-100v-400h480v400H240Zm60-60h360v-280H300v280Zm180-139Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M40-80v-360h240v360H40Zm320 0v-360h240v360H360Zm320 0v-360h240v360H680Zm-260-60h120v-240H420v240ZM40-520v-360h240v360H40Zm320 0v-360h240v360H360Zm320 0v-360h240v360H680Zm-580-60h120v-240H100v240Zm640 0h120v-240H740v240Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M220-634h390v-96q0-54.167-37.882-92.083-37.883-37.917-92-37.917Q426-860 388-822.083 350-784.167 350-730h-60q0-79 55.606-134.5t134.5-55.5Q559-920 614.5-864.425T670-730v96h70q24.75 0 42.375 17.625T800-574v434q0 24.75-17.625 42.375T740-80H220q-24.75 0-42.375-17.625T160-140v-434q0-24.75 17.625-42.375T220-634Zm260.168 354Q512-280 534.5-302.031T557-355q0-30-22.668-54.5t-54.5-24.5Q448-434 425.5-409.5t-22.5 55q0 30.5 22.668 52.5t54.5 22Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M220-634h390v-96q0-54.167-37.882-92.083-37.883-37.917-92-37.917Q426-860 388-822.083 350-784.167 350-730h-60q0-79 55.606-134.5t134.5-55.5Q559-920 614.5-864.425T670-730v96h70q24.75 0 42.375 17.625T800-574v434q0 24.75-17.625 42.375T740-80H220q-24.75 0-42.375-17.625T160-140v-434q0-24.75 17.625-42.375T220-634Zm0 494h520v-434H220v434Zm260.168-140Q512-280 534.5-302.031T557-355q0-30-22.668-54.5t-54.5-24.5Q448-434 425.5-409.5t-22.5 55q0 30.5 22.668 52.5t54.5 22ZM220-140v-434 434Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480.168-280Q512-280 534.5-302.031T557-355q0-30-22.668-54.5t-54.5-24.5Q448-434 425.5-409.5t-22.5 55q0 30.5 22.668 52.5t54.5 22ZM220-80q-24.75 0-42.375-17.625T160-140v-434q0-24.75 17.625-42.375T220-634h330v-96q0-78.85 55.606-134.425Q661.212-920 740.106-920T874.5-864.425Q930-808.85 930-730h-60q0-54-37.882-92-37.883-38-92-38Q686-860 648-822.083 610-784.167 610-730v96h130q24.75 0 42.375 17.625T800-574v434q0 24.75-17.625 42.375T740-80H220Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M220-140h520v-434H220v434Zm260.168-140Q512-280 534.5-302.031T557-355q0-30-22.668-54.5t-54.5-24.5Q448-434 425.5-409.5t-22.5 55q0 30.5 22.668 52.5t54.5 22ZM220-140v-434 434Zm0 60q-24.75 0-42.375-17.625T160-140v-434q0-24.75 17.625-42.375T220-634h330v-96q0-78.85 55.606-134.425Q661.212-920 740.106-920T874.5-864.425Q930-808.85 930-730h-60q0-54-37.882-92-37.883-38-92-38Q686-860 648-822.083 610-784.167 610-730v96h130q24.75 0 42.375 17.625T800-574v434q0 24.75-17.625 42.375T740-80H220Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m256-120-42-42 196-196q24-24 32-44t8-59v-265l-90 90-42-42 162-162 162 162-42 42-90-90v265q0 39 8 59t32 44l196 196-42 42-224-224-224 224Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M682-160 446-396v-328L324-602l-43-43 195-195 195 195-43 43-122-122v303l218 218-42 43Zm-409 0-43-43 162-162 43 43-162 162Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M402-240v-60h59l121-139-121-141h-74l-71 366q-8 45-34 69.5T215-120q-41 0-68.5-24T119-204q0-27 15-43.5t39-16.5q21 0 34.5 12t13.5 32q0 11-4.5 20.5T204-184q4 2 8.5 3t9.5 1q13 0 22-12.5t13-32.5l69-355H200v-60h137l21-106q9-45 36-69.5t67-24.5q41 0 67.5 24t26.5 60q0 27-15 43.5T501-696q-20 0-34-11.5T453-738q0-10 4-19.5t10-15.5q-2-2-6-3.5t-8-1.5q-13 0-22.5 12T417-735l-18 95h189v60h-47l83 96 78-96h-48v-60h186v60h-58L662-439l120 139h58v60H654v-60h48l-80-93-82 93h48v60H402Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M479.825-478Q467-478 458.5-486.625T450-508v-346q0-12.75 8.675-21.375 8.676-8.625 21.5-8.625 12.825 0 21.325 8.625T510-854v346q0 12.75-8.675 21.375-8.676 8.625-21.5 8.625ZM480-118q-75 0-140.5-28.5t-114-77q-48.5-48.5-77-114T120-478q0-64 22.5-123.5T207-709q9-10 22-10.5t22.75 9.25Q260-702 258.5-689.5T249-667q-34 39-51.5 88.237Q180-529.527 180-478q0 125.357 87.321 212.679Q354.643-178 480-178t212.679-87.321Q780-352.643 780-478q0-53-17.5-101.5T711-668q-8.333-10.045-9.167-22.023Q701-702 709-710q10-10 24-9t23 12q42 48 63 107t21 122q0 75-28.5 140.5t-77 114q-48.5 48.5-114 77T480-118Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480.235-380Q522-380 551-409.235q29-29.236 29-71Q580-522 550.765-551q-29.236-29-71-29Q438-580 409-550.765q-29 29.236-29 71Q380-438 409.235-409q29.236 29 71 29Zm.031 300q-82.734 0-155.5-31.5t-127.266-86q-54.5-54.5-86-127.341Q80-397.681 80-480.5q0-82.819 31.5-155.659Q143-709 197.5-763t127.341-85.5Q397.681-880 480.5-880q82.819 0 155.659 31.5Q709-817 763-763t85.5 127Q880-563 880-480.266q0 82.734-31.5 155.5T763-197.684q-54 54.316-127 86Q563-80 480.266-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480.235-380Q522-380 551-409.235q29-29.236 29-71Q580-522 550.765-551q-29.236-29-71-29Q438-580 409-550.765q-29 29.236-29 71Q380-438 409.235-409q29.236 29 71 29Zm.031 300q-82.734 0-155.5-31.5t-127.266-86q-54.5-54.5-86-127.341Q80-397.681 80-480.5q0-82.819 31.5-155.659Q143-709 197.5-763t127.341-85.5Q397.681-880 480.5-880q82.819 0 155.659 31.5Q709-817 763-763t85.5 127Q880-563 880-480.266q0 82.734-31.5 155.5T763-197.684q-54 54.316-127 86Q563-80 480.266-80Zm.234-60Q622-140 721-239.5t99-241Q820-622 721.188-721 622.375-820 480-820q-141 0-240.5 98.812Q140-622.375 140-480q0 141 99.5 240.5t241 99.5Zm-.5-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M626-533q22.5 0 38.25-15.75T680-587q0-22.5-15.75-38.25T626-641q-22.5 0-38.25 15.75T572-587q0 22.5 15.75 38.25T626-533Zm-292 0q22.5 0 38.25-15.75T388-587q0-22.5-15.75-38.25T334-641q-22.5 0-38.25 15.75T280-587q0 22.5 15.75 38.25T334-533Zm146 272q66 0 121.5-35.5T682-393H278q26 61 81 96.5T480-261Zm0 181q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M626-533q22.5 0 38.25-15.75T680-587q0-22.5-15.75-38.25T626-641q-22.5 0-38.25 15.75T572-587q0 22.5 15.75 38.25T626-533Zm-292 0q22.5 0 38.25-15.75T388-587q0-22.5-15.75-38.25T334-641q-22.5 0-38.25 15.75T280-587q0 22.5 15.75 38.25T334-533Zm146 272q66 0 121.5-35.5T682-393H278q26 61 81 96.5T480-261Zm0 181q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm0-400Zm0 340q142.375 0 241.188-98.812Q820-337.625 820-480t-98.812-241.188Q622.375-820 480-820t-241.188 98.812Q140-622.375 140-480t98.812 241.188Q337.625-140 480-140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M626-533q22.5 0 38.25-15.75T680-587q0-22.5-15.75-38.25T626-641q-22.5 0-38.25 15.75T572-587q0 22.5 15.75 38.25T626-533Zm-292 0q22.5 0 38.25-15.75T388-587q0-22.5-15.75-38.25T334-641q-22.5 0-38.25 15.75T280-587q0 22.5 15.75 38.25T334-533Zm146.174 116Q413-417 358.5-379.5T278-280h404q-25-63-79.826-100-54.826-37-122-37ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M626-533q22.5 0 38.25-15.75T680-587q0-22.5-15.75-38.25T626-641q-22.5 0-38.25 15.75T572-587q0 22.5 15.75 38.25T626-533Zm-292 0q22.5 0 38.25-15.75T388-587q0-22.5-15.75-38.25T334-641q-22.5 0-38.25 15.75T280-587q0 22.5 15.75 38.25T334-533Zm146.174 116Q413-417 358.5-379.5T278-280h404q-25-63-79.826-100-54.826-37-122-37ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm0-400Zm0 340q142.375 0 241.188-98.812Q820-337.625 820-480t-98.812-241.188Q622.375-820 480-820t-241.188 98.812Q140-622.375 140-480t98.812 241.188Q337.625-140 480-140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M620-80v-95L310-330H120v-220h175l125-140v-190h220v220H474L340-510v129l280 139v-58h220v220H620Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M620-80v-95L310-330H120v-220h175l125-140v-190h220v220H474L340-510v129l280 139v-58h220v220H620ZM480-720h100v-100H480v100ZM180-390h100v-100H180v100Zm500 250h100v-100H680v100ZM530-770ZM230-440Zm500 250Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M140-80q-24 0-42-18t-18-42v-511q0-22 15-38.5t35-24.5l496-200 19 50-359 144h534q24 0 42 18t18 42v520q0 24-18 42t-42 18H140Zm0-60h680v-310H140v310Zm179.183-63Q360-203 388-231.183q28-28.183 28-69T387.817-369q-28.183-28-69-28T250-368.817q-28 28.183-28 69T250.183-231q28.183 28 69 28ZM140-510h520v-60h60v60h100v-150H140v150Zm0 370v-310 310Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M360-266h230q14 0 23.5-6t16.5-18l78-182q2-5 3.5-15t1.5-15v-24q0-14-6.5-20.5T686-553H472l29-138q2-8 0-15t-7-12l-21-22-161 174-8 16q-4 8-4 17v207q0 23 18 41.5t42 18.5ZM480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M360-266h230q14 0 23.5-6t16.5-18l78-182q2-5 3.5-15t1.5-15v-24q0-14-6.5-20.5T686-553H472l29-138q2-8 0-15t-7-12l-21-22-161 174-8 16q-4 8-4 17v207q0 23 18 41.5t42 18.5ZM480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M232-318h336v-21q0-46-45-72.5T400-438q-78 0-123 26.5T232-339v21Zm168-175q35 0 57.5-22.5T480-573q0-35-22.5-57.5T400-653q-35 0-57.5 22.5T320-573q0 35 22.5 57.5T400-493ZM140-160q-24 0-42-18t-18-42v-520q0-24 18-42t42-18h520q24 0 42 18t18 42v215l160-160v410L720-435v215q0 24-18 42t-42 18H140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M880-275 720-435v111L244-800h416q24 0 42 18t18 42v215l160-160v410ZM848-27 39-836l42-42L890-69l-42 42ZM159-800l561 561v19q0 24-18 42t-42 18H140q-24 0-42-18t-18-42v-520q0-24 18-42t42-18h19Zm73 482h336v-21q0-46-45-72.5T400-438q-78 0-123 26.5T232-339v21Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M313-409h247q14 0 23.5-10t9.5-24v-93l87 87v-227l-87 87v-94q0-14-9.5-23.5T560-716H313q-14 0-23.5 9.5T280-683v240q0 14 9.5 24t23.5 10ZM80-80v-740q0-24 18-42t42-18h680q24 0 42 18t18 42v520q0 24-18 42t-42 18H240L80-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M313-409h247q14.025 0 23.513-9.775Q593-428.55 593-443v-93l87 87v-227l-87 87v-94q0-14.025-9.487-23.513Q574.025-716 560-716H313q-14.025 0-23.513 9.487Q280-697.025 280-683v240q0 14.45 9.487 24.225Q298.975-409 313-409ZM80-80v-740q0-24 18-42t42-18h680q24 0 42 18t18 42v520q0 24-18 42t-42 18H240L80-80Zm134-220h606v-520H140v600l74-80Zm-74 0v-520 520Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M513-140H140q-24 0-42-18t-18-42v-540q0-24 18-42t42-18h694q24 0 42 18t18 42v246h-60v-246H140v540h373v60ZM395-297v-346l263 173-263 173ZM730-40l-5-48q-20-6-41-17.5T650-131l-42 20-35-54 38-30q-5-23-5-41.5t5-41.5l-38-30 35-55 42 20q13-12 34-24t41-18l5-49h60l6 49q20 6 41 18t34 24l42-20 35 55-38 30q5 23 5 41.5t-5 41.5l38 30-35 54-42-20q-13 14-34 25.5T796-88l-6 48h-60Zm30-95q44 0 73-29t29-73q0-44-29-73t-73-29q-44 0-73 29t-29 73q0 44 29 73t73 29Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M200-360v-240h160l200-200v640L360-360H200Zm420 48v-337q54 17 87 64t33 105q0 59-33 105t-87 63Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M200-360v-240h160l200-200v640L360-360H200Zm420 48v-337q54 17 87 64t33 105q0 59-33 105t-87 63ZM500-648 387-540H260v120h127l113 109v-337ZM378-480Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M560-131v-62q97-28 158.5-107.5T780-481q0-101-61-181T560-769v-62q124 28 202 125.5T840-481q0 127-78 224.5T560-131ZM120-360v-240h160l200-200v640L280-360H120Zm420 48v-337q55 17 87.5 64T660-480q0 57-33 104t-87 64Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M560-131v-62q97-28 158.5-107.5T780-481q0-101-61-181T560-769v-62q124 28 202 125.5T840-481q0 127-78 224.5T560-131ZM120-360v-240h160l200-200v640L280-360H120Zm420 48v-337q55 17 87.5 64T660-480q0 57-33 104t-87 64ZM420-648 307-540H180v120h127l113 109v-337Zm-94 168Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M775-480v-360h60v360h-60ZM286-80l-47-171q-55-35-87-95t-32-134q0-74 32-134.5t87-94.5l47-171h228l47 171q55 34 87 94.5T680-480q0 74-32 134t-87 95L514-80H286Zm114-180q92 0 156-64t64-156q0-92-64-156t-156-64q-92 0-156 64t-64 156q0 92 64 156t156 64Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M780-480v-360h60v360h-60ZM286-80l-47-171q-55-35-87-95t-32-134q0-74 32-134.5t87-94.5l47-171h228l47 171q55 34 87 94.5T680-480q0 74-32 134t-87 95L514-80H286Zm114-180q92 0 156-64t64-156q0-92-64-156t-156-64q-92 0-156 64t-64 156q0 92 64 156t156 64Zm-87-484q23-7 44.5-10.5T400-758q21 0 42.5 3.5T487-744l-18-76H331l-18 76Zm18 604h138l18-76q-23 6-44.5 9.5T400-203q-21 0-42.5-3.5T313-216l18 76Zm-18-680h174-174Zm18 680h-18 174-156Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M230-120q-63 0-106.5-43.5T80-270q0-63 43.5-106.5T230-420q63 0 106.5 43.5T380-270q0 63-43.5 106.5T230-120Zm501 0q-63 0-106.5-43.5T581-270q0-63 43.5-106.5T731-420q63 0 106.5 43.5T881-270q0 63-43.5 106.5T731-120ZM481-541q-63 0-106.5-43.5T331-691q0-63 43.5-106.5T481-841q63 0 106.5 43.5T631-691q0 63-43.5 106.5T481-541Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M230-120q-63 0-106.5-43.5T80-270q0-63 43.5-106.5T230-420q63 0 106.5 43.5T380-270q0 63-43.5 106.5T230-120Zm501 0q-63 0-106.5-43.5T581-270q0-63 43.5-106.5T731-420q63 0 106.5 43.5T881-270q0 63-43.5 106.5T731-120Zm-501.089-60Q267-180 293.5-206.411q26.5-26.412 26.5-63.5Q320-307 293.589-333.5q-26.412-26.5-63.5-26.5Q193-360 166.5-333.589q-26.5 26.412-26.5 63.5Q140-233 166.411-206.5q26.412 26.5 63.5 26.5Zm501 0Q768-180 794.5-206.411q26.5-26.412 26.5-63.5Q821-307 794.589-333.5q-26.412-26.5-63.5-26.5Q694-360 667.5-333.589q-26.5 26.412-26.5 63.5Q641-233 667.411-206.5q26.412 26.5 63.5 26.5ZM481-541q-63 0-106.5-43.5T331-691q0-63 43.5-106.5T481-841q63 0 106.5 43.5T631-691q0 63-43.5 106.5T481-541Zm-.089-60Q518-601 544.5-627.411q26.5-26.412 26.5-63.5Q571-728 544.589-754.5q-26.412-26.5-63.5-26.5Q444-781 417.5-754.589q-26.5 26.412-26.5 63.5Q391-654 417.411-627.5q26.412 26.5 63.5 26.5Zm.089-90Zm250 421Zm-501 0Z\"/></svg>",
}

var jsutil = `function d(idstr){return document.getElementById(idstr);}
function c(csstr){return document.getElementsByClassName(csstr);}
function h(html){var div = document.createElement('div');div.innerHTML=html;return div.firstChild;}
function submit(URL, PARAMTERS,newWindow){var temp_form = document.createElement("form");if(newWindow){temp_form.target = '_blank';}temp_form.action = URL;temp_form.method = "post";temp_form.style.display = "none";for (var item in PARAMTERS) {var opt = document.createElement("textarea");opt.name = item;opt.value = PARAMTERS[item];temp_form.appendChild(opt);}document.body.appendChild(temp_form);temp_form.submit();}
!function(e,t){"object"==typeof exports&&"undefined"!=typeof module?module.exports=t():"function"==typeof define&&define.amd?define(t):(e=e||self,function(){var n=e.Cookies,r=e.Cookies=t();r.noConflict=function(){return e.Cookies=n,r}}())}(this,function(){"use strict";var e={read:function(e){return e.replace(/(%[\dA-F]{2})+/gi,decodeURIComponent)},write:function(e){return encodeURIComponent(e).replace(/%(2[346BF]|3[AC-F]|40|5[BDE]|60|7[BCD])/g,decodeURIComponent)}};function t(e){for(var t=1;t<arguments.length;t++){var n=arguments[t];for(var r in n)e[r]=n[r]}return e}return function n(r,o){function i(e,n,i){if("undefined"!=typeof document){"number"==typeof(i=t({},o,i)).expires&&(i.expires=new Date(Date.now()+864e5*i.expires)),i.expires&&(i.expires=i.expires.toUTCString()),n=r.write(n,e),e=encodeURIComponent(e).replace(/%(2[346B]|5E|60|7C)/g,decodeURIComponent).replace(/[()]/g,escape);var c="";for(var u in i)i[u]&&(c+="; "+u,!0!==i[u]&&(c+="="+i[u].split(";")[0]));return document.cookie=e+"="+n+c}}return Object.create({set:i,get:function(t){if("undefined"!=typeof document&&(!arguments.length||t)){for(var n=document.cookie?document.cookie.split("; "):[],o={},i=0;i<n.length;i++){var c=n[i].split("="),u=c.slice(1).join("=");'"'===u[0]&&(u=u.slice(1,-1));try{var f=e.read(c[0]);if(o[f]=r.read(u,f),t===f)break}catch(e){}}return t?o[t]:o}},remove:function(e,n){i(e,"",t({},n,{expires:-1}))},withAttributes:function(e){return n(this.converter,t({},this.attributes,e))},withConverter:function(e){return n(t({},this.converter,e),this.attributes)}},{attributes:{value:Object.freeze(o)},converter:{value:Object.freeze(r)}})}(e,{path:"/"})});
function postfile(url,formdata,funcComplete,funcProgress) {
xmlhttp=null;
if(window.ActiveXObject){xmlhttp = new ActiveXObject("Microsoft.XMLHTTP");}else if (window.XMLHttpRequest) {xmlhttp = new XMLHttpRequest();}
if(xmlhttp==false){return false;}
xmlhttp.open("POST", url, true);
xmlhttp.onload = function(evt){funcComplete(evt.target.responseText);};
xmlhttp.onerror =  function(evt){funcProgress(-1);};
xmlhttp.upload.onprogress=function progressFunction(evt){funcProgress(evt.loaded/evt.total);}
xmlhttp.send(formdata);
}
function obj2urlparam(data){if(typeof(data) == 'undefined' || data == null || typeof(data) != 'object') {return '';}var urlp="";for(var k in data) {urlp += ((urlp.indexOf("=") != -1) ? "&" : "") + k + "=" + encodeURI(data[k]);}return urlp;}
function obj2formdata(data){if(typeof(data) == 'undefined' || data == null || typeof(data) != 'object') {return '';}var urlp=new FormData;for(var k in data) {urlp.append(k,data[k]);}return urlp;}
function post(url,arg,recvfunc) {
xmlhttp=null;
if (window.ActiveXObject) {xmlhttp = new ActiveXObject("Microsoft.XMLHTTP");}else if (window.XMLHttpRequest) {xmlhttp = new XMLHttpRequest();}
xmlhttp.onreadystatechange = function() {
if (xmlhttp.readyState == 4) {
if (xmlhttp.status == 200) {
recvfunc(xmlhttp.responseText);
}}};
if(xmlhttp==false){return false;}
xmlhttp.open("POST", url, true);
if(arg.constructor==FormData){
xmlhttp.send(arg);
}else{
xmlhttp.send(obj2formdata(arg));
}
}

function getCookie(name) {var arr, reg = new RegExp("(^| )"+name+"=([^;]*)(;|$)"); if(arr=document.cookie.match(reg)) { return unescape(arr[2]); } else { return null; } }
function setCookie(name,value,path,hour){if(path=="")path="/";if(hour==-1)hour=9999999; var exp = new Date(); exp.setTime(exp.getTime() + hour*60*60*1000); document.cookie = name + "="+ escape (value) + ";expires=" + exp.toGMTString()+";path="+path; }
function clearAllCookies(path){var cks=document.cookie.split(";");for(k in cks)setCookie(cks[k].split('=')[0],"",path,0);}
function setAllCookies(cookies){var cks=cookies.split(";");for(k in cks){var ckls=cks[k].split('=');setCookie(ckls[0],ckls[1],"/",365*24);}}

function getDPI() {
	var arrDPI = new Array;
	if (window.screen.deviceXDPI) {
	    arrDPI[0] = window.screen.deviceXDPI;
	    arrDPI[1] = window.screen.deviceYDPI;
	} else {
	    var tmpNode = document.createElement("DIV");
	    tmpNode.style.cssText = "width:1in;height:1in;position:absolute;left:0px;top:0px;z-index:99;visibility:hidden";
	    document.body.appendChild(tmpNode);
	    arrDPI[0] = parseInt(tmpNode.offsetWidth);
	    arrDPI[1] = parseInt(tmpNode.offsetHeight);
	    tmpNode.parentNode.removeChild(tmpNode);
	}
	return arrDPI;
}

function pxToMm (value) {
	var inch = value/this.getDPI()[0];
	var c_value = inch * 25.4;
	return c_value;
}
 
function mmToPx(value) {
	var inch = value/25.4;
	var c_value = inch*this.getDPI()[0];
	return c_value;
}

function pxToPt(value) {
	var inch = value/this.getDPI()[0];
	var c_value = inch * 25.4;
	return c_value/0.3528;
}
 
function ptToPx(value) {
	value=value*0.3528;
	var inch = value/25.4;
	var c_value = inch*this.getDPI()[0];
	return c_value;
}

function popmsg(sec,msg){
	var div=document.createElement('div');
	div.innerHTML=msg;
	div.style.backgroundColor='white';
	div.style.backgound='absolute';
	div.style.position='absolute';
	div.style.width=mmToPx(60);
	div.style.height=mmToPx(20);
	div.style.borderStyle='dashed';
	div.style.top=document.body.scrollTop+(window.innerHeight-parseInt(div.style.height))/2;
	div.style.left=(window.innerWidth-parseInt(div.style.width))/2;
	div.id="popmsgdiv";
	document.body.appendChild(div);
	setTimeout("var popmsgdiv=d('popmsgdiv');popmsgdiv.parentNode.removeChild(popmsgdiv);",sec*1000);
}

function openurl(url,target,postp){
	var form = document.createElement("form");
	document.body.appendChild(form);
	form.method = 'post';
	form.action = url;
	form.target=target;
	for(var key in postp){
		var ei = document.createElement("input");
		ei.setAttribute(key,postp[key]);
		ei.setAttribute("type","hidden");
	}
	form.submit();
}

`

// user agent
//var useragent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/100.0.4896.75 Safari/537.36 Edg/100.0.1185.36"

var useragent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:136.0) Gecko/20100101 Firefox/136.0"

func InitLog() {
	log.SetFlags(log.Ldate | log.Ltime | log.LstdFlags)
	var loge error
	logf, loge = os.OpenFile(logroot+pana(os.Args[0])+".log", os.O_CREATE|os.O_WRONLY, 0666)
	dpr("open log file", loge, os.Args[0]+".log")
	if loge == nil {
		size, ske := logf.Seek(0, os.SEEK_END)
		if ske == nil {
			if size > GB {
				logf.Close()
				os.Rename(os.Args[0]+".log", os.Args[0]+nowfnt()+".log")
				logf, loge = os.OpenFile(os.Args[0]+".log", os.O_CREATE|os.O_WRONLY, 0666)
				dpr("open log file", loge, os.Args[0]+".log")
				if loge != nil {
					dpr("open log file error", os.Args[0]+".log")
				}
			}
			log.SetOutput(logf)
			log.Println("log start")
		}
	} else {
		dpr("log file", os.Args[0]+".log", "open log error", loge)
	}
}

func ChangeLogPath(path string) error {
	dpr("change log file to", path)
	var loge error
	if strings.LastIndexAny(path, "/\\") != -1 {
		mke := os.MkdirAll(path[:strings.LastIndexAny(path, "/\\")], 0666)
		if path[:strings.LastIndexAny(path, "/\\")] != "" && mke != nil {
			E(mke)
		}
	}
	if logf != nil {
		logf.Close()
	}
	log.SetFlags(log.Ldate | log.Ltime | log.LstdFlags)
	logf, loge = os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0666)
	if loge == nil {
		size, ske := logf.Seek(0, os.SEEK_END)
		if ske == nil {
			if size > GB {
				logf.Close()
				os.Rename(os.Args[0]+".log", os.Args[0]+nowfnt()+".log")
				logf, loge = os.OpenFile(os.Args[0]+".log", os.O_CREATE|os.O_WRONLY, 0666)
				gp("open log file", loge, os.Args[0]+".log")
				if loge != nil {
					dpr("open log file error", os.Args[0]+".log")
				}
			}
			log.SetOutput(logf)
			log.Println("log start")
		}
	} else {
		dpr("log file", path, "open error", loge)
	}
	return nil
}

var LogStackDeep int = 8
var LogStackLineEnd string = "" //\n or <<;
var warp_cnc_length_max int = 128

func E(as ...any) error {
	panic(string(zp("^", "error", runtime.P(), true, as...)))
}

func e(as ...any) error {
	return errors.New(string(zp("^", "error", runtime.P(), true, as...)))
}

var pbks s

// print for show;
func pr(aa ...any) {
	val := s(zp(",", "", "", true, aa...))
	fmt.Println(val)
}

// print no seporate
func prns(aa ...any) {
	fmt.Println(s(zp("", "", "", true, aa...)))
}

var printlevel int = 0 //2

// print debug;
func dpr(aa ...any) (rl string) {
	if printlevel <= 0 {
		rl := s(zp("^", "d", runtime.P(), true, aa...))
		log.Println(rl)
	}
	return rl
}

// print infomation;
func ipr(aa ...any) (rl string) {
	if printlevel <= 1 {
		rl := s(zp("^", "i", runtime.P(), true, aa...))
		log.Println(rl)
	}
	return rl
}

// print warning;
func wpr(aa ...any) (rl string) {
	if printlevel <= 2 {
		rl := s(zp("^", "w", runtime.P(), true, aa...))
		log.Println(rl)
	}
	return rl
}

// print error;
func epr(aa ...any) (rl string) {
	if printlevel <= 3 {
		rl := s(zp("^", "e", runtime.P(), true, aa...))
		log.Println(rl)
	}
	return rl
}

func spr(aa ...any) (rl string) {
	rl = s(zp("^", "", runtime.P(), true, aa...))
	return rl
}

// print panic;
func ppr(aa ...any) (rl string) {
	if printlevel <= 4 {
		rl := s(zp("^", "p", runtime.P(), true, aa...))
		log.Println(rl)
		panic(rl)
	}
	return rl
}

// not equal panic
func nep(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) != 0 {
		E("not equal panic", string(srl), "!=", string(srl1))
	}
}

// equal panic
func ep(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) == 0 {
		E("equal panic", string(srl), "==", string(srl1))
	}
}

// great panic
func gp(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) > 0 {
		E("great panic", string(srl), ">", string(srl1))
	}
}

// less panic
func lp(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) < 0 {
		E("less panic", string(srl), "<", string(srl1))
	}
}

// great equal panic
func gep(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) >= 0 {
		E("great equal panic", string(srl), ">", string(srl1))
	}
}

// less equal panic
func lep(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) <= 0 {
		E("less equal panic", string(srl), "<", string(srl1))
	}
}

// print to string
func ps(fmtstr string, a ...any) string {
	return fmt.Sprintf(fmtstr, a...)
}

// list to any list
func ta(a ...any) []any {
	return a
}

// current stack multi line;
func sml(stackdeep ...int) s {
	var stackbs []byte
	var deep int = 8
	if len(stackdeep) > 0 {
		if stackdeep[0] < 0 {
			deep = 99999
		} else {
			deep = stackdeep[0]
		}
	}
	var stackfiles [][]byte
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		lastnpos := strings.LastIndex(file, "/")
		if ok {
			sn := file
			if lastnpos != -1 {
				sn = file[strings.LastIndex(file[:lastnpos], "/")+1:]
			}
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if slia(funa, "./") != -1 {
					funa = funa[slia(funa, "./")+1:]
				}
				if sn != "fmt/print.go" && (ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 691) {
					stackfiles = append(stackfiles, z(fmt.Sprintf("%s[%d-%s]\n", file, line, funa)))
				} else {
					if len(stackfiles) == 0 || acmp(stackfiles[len(stackfiles)-1], "~") != 0 {
						stackfiles = append(stackfiles, z("~"))
					}
					deep += 1
				}
			} else {
				deep += 1
			}
		} else {
			break
		}
	}
	stackbs = append(stackbs, z("^file invoke sequence last => {\n")...)
	for i := len(stackfiles) - 1; i >= 0; i -= 1 {
		stackbs = append(stackbs, stackfiles[i]...)
	}
	stackbs = append(stackbs, z(" } <= file invoke sequence first\n")...)
	return s(stackbs)
}

// stack func name;
func sfn(stackdeep ...int) s {
	var deep int = 8
	if len(stackdeep) > 0 {
		if stackdeep[0] < 0 {
			deep = 99999
		} else {
			deep = stackdeep[0]
		}
	}
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		lastnpos := strings.LastIndex(file, "/")
		if ok {
			sn := file
			if lastnpos != -1 {
				sn = file[strings.LastIndex(file[:lastnpos], "/")+1:]
			}
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if slia(funa, "./") != -1 {
					funa = funa[slia(funa, "./")+1:]
				}
				if sn != "fmt/print.go" && (ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 691) {
					if slia(funa, "./\\") != -1 {
						return funa[:slia(funa, "./\\")]
					} else {
						return funa
					}
				}
			}
		} else {
			break
		}
	}
	return ""
}

// stack one line;
func sl(stackdeep ...int) s {
	var deep int = 8
	if len(stackdeep) > 0 {
		if stackdeep[0] < 0 {
			deep = 99999
		} else {
			deep = stackdeep[0]
		}
	}
	var stackbs []byte
	prena := ""
	prefuna := ""
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		lastrspos := strings.LastIndex(file, "/")
		if ok {
			lan := file[lastrspos+1:]
			sn := file
			if lastrspos != -1 {
				sn = file[strings.LastIndex(file[:lastrspos], "/")+1:]
			}
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if slia(funa, "./") != -1 {
					funa = funa[slia(funa, "./")+1:]
				}
				if sn != "fmt/print.go" && (ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 691) {
					if funa == prefuna {
						funa = ""
					} else {
						prefuna = funa
						funa = "-" + funa
					}
					if len(stackbs) == 0 {
						//stackbs = append(stackbs, []byte(fmt.Sprintf("[%s][%d]%s", nf(), line, sn))...)
						stackbs = append(stackbs, []byte(fmt.Sprintf("[%d%s]%s", line, funa, sn))...)
					} else {
						if s(prena) == s(file) {
							stackbs = append(stackbs, []byte(fmt.Sprintf(",%d%s", line, funa))...)
						} else {
							stackbs = append(stackbs, []byte(fmt.Sprintf("[%d%s]%s", line, funa, lan))...)
						}
					}
					prena = file
				} else {
					if zhs(stackbs, "~") == false {
						stackbs = append(stackbs, []byte("~")...)
					}
					deep += 1
				}
			} else {
				deep += 1
			}
		} else {
			break
		}
	}
	return s(stackbs)
}

func tnrep(a string) string {
	if UseUpperBool {
		switch a {
		case "int8":
			return "I1"
		case "int16":
			return "I2"
		case "int32":
			return "I4"
		case "int64":
			return "I8"
		case "uint8":
			return "U1"
		case "uint16":
			return "U2"
		case "uint32":
			return "U4"
		case "uint64":
			return "U8"
		case "float32":
			return "F4"
		case "float64":
			return "F8"
		case "[]int8":
			return "I1s"
		case "[]int16":
			return "I2s"
		case "[]int32":
			return "I4s"
		case "[]int64":
			return "I8s"
		case "[]uint8":
			return "U1s"
		case "[]uint16":
			return "U2s"
		case "[]uint32":
			return "U4s"
		case "[]uint64":
			return "U8s"
		case "[]float32":
			return "F4s"
		case "[]float64":
			return "F8s"
		case "[][]int8":
			return "I1d2"
		case "[][]int16":
			return "I2d2"
		case "[][]int32":
			return "I4d2"
		case "[][]int64":
			return "I8d2"
		case "[][]uint8":
			return "U1d2"
		case "[][]uint16":
			return "U2d2"
		case "[][]uint32":
			return "U4d2"
		case "[][]uint64":
			return "U8d2"
		case "[][]float32":
			return "F4d2"
		case "[][]float64":
			return "F8d2"
		case "[][][]int8":
			return "I1d3"
		case "[][][]int16":
			return "I2d3"
		case "[][][]int32":
			return "I4d3"
		case "[][][]int64":
			return "I8d3"
		case "[][][]uint8":
			return "U1d3"
		case "[][][]uint16":
			return "U2d3"
		case "[][][]uint32":
			return "U4d3"
		case "[][][]uint64":
			return "U8d3"
		case "[][][]float32":
			return "F4d3"
		case "[][][]float64":
			return "F8d3"
		case "[][][][]int8":
			return "I1d4"
		case "[][][][]int16":
			return "I2d4"
		case "[][][][]int32":
			return "I4d4"
		case "[][][][]int64":
			return "I8d4"
		case "[][][][]uint8":
			return "U1d4"
		case "[][][][]uint16":
			return "U2d4"
		case "[][][][]uint32":
			return "U4d4"
		case "[][][][]uint64":
			return "U8d4"
		case "[][][][]float32":
			return "F4d4"
		case "[][][][]float64":
			return "F8d4"
		case "string":
			return "Str"
		case "[]string":
			return "Strs"
		case "[][]string":
			return "Strd2"
		case "[][][]string":
			return "Strd3"
		case "[][][][]string":
			return "Strd4"
		}
	}
	return a
}

// bytes print for slice
func zpsli[T any](a any) (out z) {
	switch av := a.(type) {
	case []T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte(as(bv))...)
		}
		out = append(out, []byte("}")...)
	case [][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte(as(cv))...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte(as(dv))...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte("{")...)
					for ei, ev := range dv {
						if ei > 0 {
							out = append(out, []byte(",")...)
						}
						out = append(out, []byte(as(ev))...)
					}
					out = append(out, []byte("}")...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	default:
		return z(fmt.Sprintf("%#v", a))
	}
	return out
}

func zpslis[T Bytes](a any) (out z) {
	switch av := a.(type) {
	case []T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte(senq(s(bv)))...)
		}
		out = append(out, []byte("}")...)
	case [][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte(senq(s(cv)))...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte(senq(s(dv)))...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte("{")...)
					for ei, ev := range dv {
						if ei > 0 {
							out = append(out, []byte(",")...)
						}
						out = append(out, []byte(senq(s(ev)))...)
					}
					out = append(out, []byte("}")...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	default:
		return z(fmt.Sprintf("%#v", a))
	}
	return out
}

var UseUpperBool = false

// bytes print format;
func zp(sep, tag, ed string, praddr bool, as ...any) []byte {
	var spr []byte
	if tag != "" {
		spr = append(spr, z(tag+sep)...)
	}
	prvi := 0
	for _, a := range as {
		switch av := a.(type) {
		case bool:
			if UseUpperBool {
				if av {
					spr = append(spr, []byte("True"+sep)...)
				} else {
					spr = append(spr, []byte("False"+sep)...)
				}
			} else {
				spr = append(spr, []byte(fmt.Sprintf("%t"+sep, a.(bool)))...)
			}
		case string:
			if len(spr) > 0 && spr[len(spr)-1] == '\n' && len(av) > 0 && av[0] == '\n' {
				spr = append(spr, []byte(fmt.Sprintf("%s"+sep, av[1:]))...)
			} else {
				spr = append(spr, []byte(fmt.Sprintf("%s"+sep, a.(string)))...)
			}
		case []string:
			spr = append(spr, zpslis[string](a)...)
		case [][]string:
			spr = append(spr, zpslis[string](a)...)
		case [][][]string:
			spr = append(spr, zpslis[string](a)...)
		case [][][][]string:
			spr = append(spr, zpslis[string](a)...)
		case int:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int)))...)
		case uint:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint)))...)
		case []int:
			spr = append(spr, zpsli[int](a)...)
		case [][]int:
			spr = append(spr, zpsli[int](a)...)
		case [][][]int:
			spr = append(spr, zpsli[int](a)...)
		case [][][][]int:
			spr = append(spr, zpsli[int](a)...)
		case []uint:
			spr = append(spr, zpsli[uint](a)...)
		case [][]uint:
			spr = append(spr, zpsli[uint](a)...)
		case [][][]uint:
			spr = append(spr, zpsli[uint](a)...)
		case [][][][]uint:
			spr = append(spr, zpsli[uint](a)...)
		case int8:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int8)))...)
		case int16:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int16)))...)
		case int32:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int32)))...)
		case int64:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int64)))...)
		case uint8:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint8)))...)
		case uint16:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint16)))...)
		case uint32:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint32)))...)
		case uint64:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint64)))...)
		case float32:
			spr = append(spr, []byte(f4s(a.(float32))+sep)...)
		case float64:
			spr = append(spr, []byte(Fs(a.(float64))+sep)...)
		case []int8, [][]int8, [][][]int8, [][][][]int8:
			spr = append(spr, zpsli[int8](a)...)
		case []int16, [][]int16, [][][]int16, [][][][]int16:
			spr = append(spr, zpsli[int16](a)...)
		case []int32, [][]int32, [][][]int32, [][][][]int32:
			spr = append(spr, zpsli[int32](a)...)
		case []int64, [][]int64, [][][]int64, [][][][]int64:
			spr = append(spr, zpsli[int64](a)...)
		case []uint8, [][]uint8, [][][]uint8, [][][][]uint8:
			spr = append(spr, zpsli[uint8](a)...)
		case []uint16, [][]uint16, [][][]uint16, [][][][]uint16:
			spr = append(spr, zpsli[uint16](a)...)
		case []uint32, [][]uint32, [][][]uint32, [][][][]uint32:
			spr = append(spr, zpsli[uint32](a)...)
		case []uint64, [][]uint64, [][][]uint64, [][][][]uint64:
			spr = append(spr, zpsli[uint64](a)...)
		case []float32, [][]float32, [][][]float32, [][][][]float32:
			spr = append(spr, zpsli[float32](a)...)
		case []float64, [][]float64, [][][]float64, [][][][]float64:
			spr = append(spr, zpsli[float64](a)...)
		case error:
			spr = append(spr, []byte("error{"+a.(error).Error()+"}"+sep)...)
		case time.Time:
			spr = append(spr, []byte(fmt.Sprintf("%s"+sep, a.(time.Time).Format(time.RFC3339Nano)))...)
		case uintptr:
			spr = append(spr, []byte(fmt.Sprintf("%0x"+sep, av))...)
		default:
			if praddr == false {
				spr = append(spr, []byte(fmt.Sprintf("%#v"+sep, a))...)
			} else {
				spr = append(spr, []byte(fmt.Sprintf("#%p%#v"+sep, a, a))...)
			}
		}
		curcnlen := scl(s(spr))
		if curcnlen-prvi >= warp_cnc_length_max {
			if spr[len(spr)-1] != '\n' {
				spr = append(spr, '\n')
			}
		}
		prvi = curcnlen
	}
	if ed != "" {
		if bytes.HasSuffix(spr, z("\n")) {
			spr = ztrr(spr, "\r\n")
		}
		if bytes.HasSuffix(spr, z(sep)) {
			spr = append(spr, z(ed)...)
		} else {
			spr = append(spr, z(sep+ed)...)
		}
	}
	if len(spr) > 0 {
		if bytes.HasSuffix(spr, z(sep)) {
			spr = spr[:len(spr)-len(sep)]
		}
		if bytes.HasSuffix(spr, z("\n")) {
			spr = ztrr(spr, "\r\n")
		}
	}
	return spr
}

func logStrRepeat(b byte, n int) string {
	if LogStackLineEnd != "\n" {
		return ""
	}
	bs := []byte{}
	for i := 0; i < n; i += 1 {
		bs = append(bs, b)
	}
	return string(bs)
}

//wbase.go

type z = []byte
type Z = [][]byte
type s = string
type d = int64
type d4 = int32
type d2 = int16
type dd = int8

type i8 = int64
type i4 = int32
type i2 = int16
type ii = int8

type u = uint64
type u4 = uint32
type u2 = uint16
type uu = uint8
type f = float64
type f4 = float32
type I = int
type U = uint
type sg = string
type ss = []string
type D = time.Duration

var d0 = int64(0)
var d40 = int32(0)
var d20 = int16(0)
var do0 = int8(0)

var i80 = int64(0)
var i40 = int32(0)
var i20 = int16(0)
var ii0 = int8(0)

var u0 = uint64(0)
var u40 = uint32(0)
var u20 = uint16(0)
var uo0 = uint8(0)
var f0 = float64(0)
var f40 = float32(0)
var I0 = int(0)
var U0 = uint(0)
var dd0 = int8(0)
var uu0 = uint8(0)

var d1 = int64(1)
var d41 = int32(1)
var d21 = int16(1)
var do1 = int8(1)
var u1 = uint64(1)
var u41 = uint32(1)
var u21 = uint16(1)
var uo1 = uint8(1)
var f1 = float64(1)
var f41 = float32(1)

// var I1 = int(1)
// var U1 = uint(1)
var dd1 = int8(1)
var uu1 = uint8(1)
var Ima = int(math.MaxInt)
var Imi = int(math.MinInt)
var Uma = ^U0
var Umi = U0
var dma = d(math.MaxInt64)
var dmi = d(math.MinInt64)
var uma = ^u0
var umi = u0
var d4ma = d4(math.MaxInt32)
var d4mi = d4(math.MinInt32)
var u4ma = ^u40
var u4mi = u40
var d2ma = d2(math.MaxInt16)
var d2mi = d2(math.MinInt16)
var u2ma = ^u20
var u2mi = u20
var ddma = dd(math.MaxInt8)
var ddmi = dd(math.MinInt8)
var uuma = ^uu0
var uumi = uu0
var timema = time.Unix(math.MaxInt64/2, 0)
var f4mi = -math.MaxFloat32
var f4ma = math.MaxFloat32
var fmi = -math.MaxFloat64
var fma = math.MaxFloat64

const (
	KB   = 1024
	MB   = 1024 * 1024
	GB   = 1024 * 1024 * 1024
	TB   = 1024 * 1024 * 1024 * 1024
	PB   = 1024 * 1024 * 1024 * 1024 * 1024
	EB   = 1024 * 1024 * 1024 * 1024 * 1024 * 1024
	sec  = time.Second
	ms   = time.Millisecond
	Ms   = time.Microsecond
	ns   = time.Nanosecond
	Dsec = time.Second
	D1s  = 1 * time.Second
	D2s  = 2 * time.Second
	D4s  = 4 * time.Second
	D8s  = 8 * time.Second
	D16s = 16 * time.Second
	D32s = 32 * time.Second
	D1m  = 60 * time.Second
	D2m  = 2 * 60 * time.Second
	D4m  = 4 * 60 * time.Second
	D8m  = 8 * 60 * time.Second
	D16m = 16 * 60 * time.Second
	D32m = 32 * 60 * time.Second
	D1h  = 3600 * time.Second
	D2h  = 2 * 3600 * time.Second
	D4h  = 4 * 3600 * time.Second
	D8h  = 8 * 3600 * time.Second
	D16h = 16 * 3600 * time.Second
	D32h = 32 * 3600 * time.Second
	D64h = 64 * 3600 * time.Second
)

type Int interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Uint interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

type Float interface {
	~float32 | ~float64
}

type Bytes interface {
	~string | ~[]byte
}

type Sortable interface {
	~string | ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

// path seporator
var PS string = "/"
var LocalTimezoneSecs, LocalTimezoneNano uint64
var maingid uint64

// html to text var
var speccharls = []string{"&aacute;", "&acirc;", "&acute;", "&aelig;", "&agrave;", "&alefsym;", "&alpha;", "&amp;", "&and;", "&ang;", "&aring;", "&asymp;", "&atilde;", "&auml;", "&bdquo;", "&beta;", "&brvbar;", "&bull;", "&cap;", "&ccedil;", "&cedil;", "&cent;", "&chi;", "&circ;", "&clubs;", "&cong;", "&copy;", "&crarr;", "&cup;", "&curren;", "&dagger;", "&darr;", "&deg;", "&delta;", "&diams;", "&divide;", "&eacute;", "&ecirc;", "&egrave;", "&empty;", "&emsp;", "&ensp;", "&epsilon;", "&equiv;", "&eta;", "&eth;", "&euml;", "&exist;", "&fnof;", "&forall;", "&frac12;", "&frac14;", "&frac34;", "&frasl;", "&gamma;", "&ge;", "&gt;", "&harr;", "&hearts;", "&hellip;", "&iacute;", "&icirc;", "&iexcl;", "&igrave;", "&image;", "&infin;", "&int;", "&iota;", "&iquest;", "&isin;", "&iuml;", "&kappa;", "&lambda;", "&laquo;", "&larr;", "&lceil;", "&ldquo;", "&le;", "&lfloor;", "&lowast;", "&loz;", "&lrm;", "&lsaquo;", "&lsquo;", "&lt;", "&macr;", "&mdash;", "&micro;", "&middot;", "&minus;", "&mu;", "&nabla;", "&nbsp;", "&ndash;", "&ne;", "&ni;", "&not;", "&notin;", "&nsub;", "&ntilde;", "&nu;", "&oacute;", "&ocirc;", "&oelig;", "&ograve;", "&oline;", "&omega;", "&omicron;", "&oplus;", "&or;", "&ordf;", "&ordm;", "&oslash;", "&otilde;", "&otimes;", "&ouml;", "&para;", "&part;", "&permil;", "&perp;", "&phi;", "&pi;", "&piv;", "&plusmn;", "&pound;", "&prime;", "&prod;", "&prop;", "&psi;", "&quot;", "&radic;", "&raquo;", "&rarr;", "&rceil;", "&rdquo;", "&real;", "&reg;", "&rfloor;", "&rho;", "&rsaquo;", "&rsquo;", "&sbquo;", "&scaron;", "&sdot;", "&sect;", "&shy;", "&sigma;", "&sigmaf;", "&sim;", "&spades;", "&sub;", "&sube;", "&sum;", "&sup1;", "&sup2;", "&sup3;", "&sup;", "&supe;", "&szlig;", "&tau;", "&there4;", "&theta;", "&thetasym;", "&thinsp;", "&thorn;", "&tilde;", "&times;", "&trade;", "&uacute;", "&uarr;", "&ucirc;", "&ugrave;", "&uml;", "&upsih;", "&upsilon;", "&uuml;", "&weierp;", "&xi;", "&yacute;", "&yen;", "&yuml;", "&zeta;", "&zwj;", "&zwnj;", "&lang;", "&rang;", "&apos;", "&euro;", "&rlm;"}
var spechar_sym = []string{"á", "â", "´", "æ", "à", "ℵ", "α", "&", "∧", "∠", "å", "≈", "ã", "ä", "„", "β", "¦", "•", "∩", "ç", "¸", "¢", "χ", "ˆ", "♣", "≅", "©", "↵", "∪", "¤", "†", "↓", "°", "δ", "♦", "÷", "é", "ê", "è", "∅", " ", " ", "ε", "≡", "η", "ð", "ë", "∃", "ƒ", "∀", "½", "¼", "¾", "⁄", "γ", "≥", ">", "↔", "♥", "…", "í", "î", "¡", "ì", "ℑ", "∞", "∫", "ι", "¿", "∈", "ï", "κ", "λ", "«", "←", "⌈", "“", "≤", "⌊", "∗", "◊", "‎", "‹", "‘", "<", "¯", "—", "µ", "·", "−", "μ", "∇", " ", "–", "≠", "∋", "¬", "∉", "⊄", "ñ", "ν", "ó", "ô", "œ", "ò", "‾", "ω", "ο", "⊕", "∨", "ª", "º", "ø", "õ", "⊗", "ö", "¶", "∂", "‰", "⊥", "φ", "π", "ϖ", "±", "£", "′", "∏", "∝", "ψ", "\"", "√", "»", "→", "⌉", "”", "ℜ", "®", "⌋", "ρ", "›", "’", "‚", "š", "⋅", "§", "­", "σ", "ς", "∼", "♠", "⊂", "⊆", "∑", "¹", "²", "³", "⊃", "⊇", "ß", "τ", "∴", "θ", "ϑ", " ", "þ", "˜", "×", "™", "ú", "↑", "û", "ù", "¨", "ϒ", "υ", "ü", "℘", "ξ", "ý", "¥", "ÿ", "ζ", "‍", "‌", "⟨", "⟩", "'", "€", "‏"}
var specialcharmap sync.Map
var MAXHTMLNAMETAG int = 6

// path seporate symbol;
func init() {
	maingid = runtime.GID()
	_, offset := time.Now().Zone()
	LocalTimezoneSecs = uint64(offset)
	if fie("LocalTimezoneSecs") {
		LocalTimezoneSecs = su(s(fir("LocalTimezoneSecs")))
	}
	LocalTimezoneNano = LocalTimezoneSecs * 1000000000
	rand.Seed(time.Now().Unix())
	pl := os.Getenv("WalogPrintLevel")
	if len(pl) > 0 {
		plevel := sI(pl)
		printlevel = plevel
	}
	log.SetFlags(log.Lmicroseconds | log.Ldate | log.Ltime)
	logroot = apdi()
	if Irndn(2) == 0 {
		uagent = sr(uagent, "135", Is(35+Irndn(100)))
	} else {
		uagent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/100.0.4896.75 Safari/537.36 Edg/100.0.1185.36"
		uagent = sr(uagent, "237", Is(5+Irndn(300)))
		uagent = sr(uagent, "38", Is(5+Irndn(100)))
	}
	// 仅仅显示时打印为\比较好,程序中固定路径都写为/;
	if runtime.GOOS == "windows" {
		PS = "\\"
	} else {
		PS = "/"
	}
	loadcncharsm()
	//html to text init
	for i := 0; i < len(speccharls); i++ {
		specialcharmap.Store(string(speccharls[i]), string(spechar_sym[i]))
		if len(speccharls[i]) > MAXHTMLNAMETAG {
			MAXHTMLNAMETAG = len(speccharls[i])
		}
	}

}

// system path standard;
func ToOSPath(pa s) s {
	return regexp.MustCompile("[/\\\\]+").ReplaceAllString(pa, PS)
}

func setlogroot(pa s) {
	logroot = pa
}

// is path dir;
func isdi(pa s) bool {
	if len(pa) > 0 && (die(pa) || pa[len(pa)-1] == '/' || pa[len(pa)-1] == '\\') {
		return true
	}
	return false
}

func islink(a any) bool {
	switch v := a.(type) {
	case string:
		st := pastat(v)
		if st != nil && st.Mode() == os.ModeSymlink {
			return true
		}
	case []byte:
		st := pastat(s(v))
		if st != nil && st.Mode() == os.ModeSymlink {
			return true
		}
	case fs.FileInfo:
		if v.Mode() == os.ModeSymlink {
			return true
		}
	case fs.DirEntry:
		if v.Type() == os.ModeSymlink {
			return true
		}
	}
	return false
}

// uint64 to hex string;
func uh(v u) string {
	return fmt.Sprintf("%016X", v)
}

func ah(a any) string {
	switch v := a.(type) {
	case int:
		return fmt.Sprintf("%x", int64(v))
	case uint:
		return fmt.Sprintf("%x", uint64(v))
	case int8:
		return fmt.Sprintf("%x", int64(v))
	case int16:
		return fmt.Sprintf("%x", int64(v))
	case int32:
		return fmt.Sprintf("%x", int64(v))
	case int64:
		return fmt.Sprintf("%x", int64(v))
	case uint8:
		return fmt.Sprintf("%x", uint64(v))
	case uint16:
		return fmt.Sprintf("%x", uint64(v))
	case uint32:
		return fmt.Sprintf("%x", uint64(v))
	case uint64:
		return fmt.Sprintf("%x", uint64(v))
	case float32:
		return fmt.Sprintf("%x", math.Float32bits(v))
	case float64:
		return fmt.Sprintf("%x", math.Float64bits(v))
	case bool:
		if v {
			return fmt.Sprintf("%x", 1)
		} else {
			return fmt.Sprintf("%x", 0)
		}
	case []byte:
		return hex.EncodeToString(v)
	case string:
		return hex.EncodeToString(z(v))
	default:
		E("unknow type:" + tn(a))
	}
	return ""
}

// strings prefix same length
func spsame(s1, s2 string) (same int) {
	m := min(len(s1), len(s2))
	for i := 0; i < m; i += 1 {
		if s1[i] == s2[i] {
			same += 1
		} else {
			break
		}
	}
	return same
}

// string to uint64;
func su(v string) (uv u) {
	uv, _ = strconv.ParseUint(s(v), 10, 64)
	return uv
}

// string to uint32;
func su4(v string) (r u4) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return u4(uv)
}

// string bytes to uint32;
func szu4(v z) (r u4) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return u4(uv)
}

// string to uint16;
func su2(v string) (r u2) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return u2(uv)
}

// string bytes to uint16;
func szu2(v z) (r u2) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return u2(uv)
}

// string to uint8;
func suu(v string) (r uu) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return uu(uv)
}

// string bytes to uint8;
func szuu(v z) (r uu) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return uu(uv)
}

// int64 to sting;
func ds(v any) string {
	return strconv.FormatInt(nd(v), 10)
}

// int64 to sting;
func dsz(v any) []byte {
	return z(ds(v))
}

// int64 to fix length sting;
func dfs(v any, n int) string {
	return fmt.Sprintf("%0"+Is(n)+"d", v)
}

// int64 to sting;
func d4s(v any) string {
	return strconv.FormatInt(nd4d(v), 10)
}

// int32 to sting;
func d4sz(v any) []byte {
	return z(d4s(v))
}

// int64 to sting;
func d2s(v any) string {
	return strconv.FormatInt(nd2d(v), 10)
}

// int16 to sting;
func d2sz(v any) []byte {
	return z(d2s(v))
}

// int64 to sting;
func dds(v any) string {
	return strconv.FormatInt(nddd(v), 10)
}

// int8 to sting;
func ddsz(v any) []byte {
	return z(dds(v))
}

// uint64 to sting;
func usz(v u) []byte {
	return z(us(v))
}

// uint64 to string;
func us(v any) string {
	return strconv.FormatUint(nu(v), 10)
}

// uint64 to hex string;
func uhs(v any) string {
	return strconv.FormatUint(nu(v), 16)
}

// uint32 to sting;
func u4sz(v any) []byte {
	return z(u4s(v))
}

// uint64 to string;
func u4s(v any) string {
	return strconv.FormatUint(nu4u(v), 10)
}

// uint16 to sting;
func u2sz(v u2) []byte {
	return z(u2s(v))
}

// uint64 to string;
func u2s(v any) string {
	return strconv.FormatUint(nu2u(v), 10)
}

// string to int64;
func sd(v string) (uv d) {
	uv, _ = strconv.ParseInt(v, 10, 64)
	return uv
}

// string to int64;
func szd(v []byte) (uv d) {
	uv, _ = strconv.ParseInt(s(v), 10, 64)
	return uv
}

// string to int64;
func szu(v []byte) (uv u) {
	uv, _ = strconv.ParseUint(s(v), 10, 64)
	return uv
}

// string to int64;
func sd4(v string) (r d4) {
	uv, _ := strconv.ParseInt(v, 10, 64)
	return d4(uv)
}

// string bytes to int64;
func szd4(v z) (r d4) {
	uv, _ := strconv.ParseInt(s(v), 10, 64)
	return d4(uv)
}

// string to int64;
func sd2(v string) (r d2) {
	uv, _ := strconv.ParseInt(v, 10, 64)
	return d2(uv)
}

// string bytes to int64;
func szd2(v z) (r d2) {
	uv, _ := strconv.ParseInt(s(v), 10, 64)
	return d2(uv)
}

// string to int64;
func sdd(v string) (r dd) {
	return dd(v[0])
}

// string bytes to int8;
func szdd(v []byte) (out dd) {
	uv, _ := strconv.ParseInt(s(v), 10, 64)
	return dd(uv)
}

// prefix float;
func preFsz(av any) z {
	var v z
	switch av.(type) {
	case string:
		v = z(av.(string))
	case z:
		v = av.(z)
	default:
		return nil
	}
	b := z{}
	i := 0
	if len(v) > 0 && v[0] == '-' {
		b = append(b, v[0])
		i += 1
	} else if len(v) > 0 && v[0] == '+' {
		b = append(b, v[0])
		i += 1
	}
	bdot := false
	be := false
	besign := false
	for ; i < len(v); i += 1 {
		if bdot == false && uuisd(v[i]) {
			b = append(b, v[i])
		} else if bdot == true && uuisd(v[i]) {
			b = append(b, v[i])
		} else if bdot == false && v[i] == '.' && i+1 < len(v) && uuisd(v[i+1]) {
			bdot = true
			b = append(b, v[i])
		} else if be == false && (v[i] == 'e' || v[i] == 'E') && i+1 < len(v) && uuisd(v[i+1]) {
			be = true
			b = append(b, v[i])
		} else if be == true && besign == false && (v[i] == '-' || v[i] == '+') && i+1 < len(v) && uuisd(v[i+1]) {
			besign = true
			b = append(b, v[i])
		} else {
			break
		}
	}
	return b
}

// float64 to string to bytes;
func fsz(v any) z {
	return []byte(Fs(v))
}

// float64 to string;16位最高9007199254740992,以上单数变双数;
func Fs(v any) string {
	return strconv.FormatFloat(nF(v), 'g', 16, 64)
}

// float64 to fix length string;
func ffs(v any, n int) string {
	if n > 16 {
		n = 16
	}
	return fmt.Sprintf("%0"+Is(n)+"g", v)
}

// float32 to uint32 bits
func f4u4bit(v f4) (out u4) {
	return math.Float32bits(v)
}

// float64 to uint64 bits
func fub(v f) (out u) {
	return math.Float64bits(v)
}

// f4 to string bytes;
func f4sz(v any) z {
	return []byte(f4s(v))
}

// float32 to string;
func f4s(v any) string {
	return strconv.FormatFloat(nF(v), 'g', 7, 32)
}

// float32 to fix length string;
func f4fs(v any, n int) string {
	if n > 7 {
		n = 7
	}
	return fmt.Sprintf("%0"+Is(n)+"g", v)
}

func numfs(a any, n int) s {
	switch a.(type) {
	case int:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case int8:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case int16:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case int32:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case int64:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint8:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint16:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint32:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint64:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case float32:
		return fmt.Sprintf("%0"+Is(n)+"g", a)
	case float64:
		return fmt.Sprintf("%0"+Is(n)+"g", a)
	default:
		E("type error", tn(a), a)
	}
	return ""
}

// string to float64; science format:1.324324e234; pow format: 1.234324p32432.3241324
func sf(v s) (fv f) {
	fv, _ = strconv.ParseFloat(s(v), 64)
	return fv
}
func szf(v z) (fv f) {
	fv, _ = strconv.ParseFloat(s(v), 64)
	return fv
}

// string to float32;
func sf4(v string) (f4v f4) {
	fv, _ := strconv.ParseFloat(s(v), 64)
	return f4(fv)
}

// string bytes to float32;
func szf4(v z) (f4v f4) {
	fv, _ := strconv.ParseFloat(s(v), 64)
	return f4(fv)
}

// hex to int64
func hd(v s) int64 {
	i, ie := strconv.ParseInt(v, 16, 64)
	if ie == nil {
		return i
	}
	return 0
}

// hex to uint
func hU(v s) uint {
	i, ie := strconv.ParseInt(v, 16, 64)
	if ie == nil {
		return uint(i)
	}
	return 0
}

// hex to uint64
func hu(v s) uint64 {
	i, ie := strconv.ParseInt(v, 16, 64)
	if ie == nil {
		return uint64(i)
	}
	return 0
}

// hex to int
func hI(v s) int {
	i, ie := strconv.ParseInt(v, 16, 64)
	if ie == nil {
		return int(i)
	}
	return 0
}

// hex to byte
func huu(v s) byte {
	i, ie := strconv.ParseInt(v, 16, 64)
	if ie == nil {
		return byte(i)
	}
	return 0
}

// string to int;
func sI(v string) (uv I) {
	b := apreI(v)
	uv2, _ := strconv.ParseInt(s(b), 10, 64)
	return I(uv2)
}

// int to string bytes;
func Isz(v any) z {
	return z(Is(v))
}

// int to string;
func Is(v any) string {
	return strconv.FormatInt(nd(v), 10)
}

// string bytes to int;
func szI(v z) (uv I) {
	b := apreI(s(v))
	uv2, _ := strconv.ParseInt(s(b), 10, 64)
	return I(uv2)
}

// uint to string
func Usz(v any) z {
	return z(Us(v))
}

// uint to string
func Us(v any) string {
	return strconv.FormatUint(nu(v), 10)
}

// string to uint
func sU(v string) (uv U) {
	b := apreI(v)
	uv2, _ := strconv.ParseUint(s(b), 10, 64)
	return U(uv2)
}

// prefix integer;
func apreI(av any) z {
	var v z
	switch av.(type) {
	case string:
		v = z(av.(string))
	case []byte:
		v = z(av.(z))
	default:
		return nil
	}
	b := z{}
	i := 0
	if len(v) > 0 && v[0] == '-' {
		b = append(b, v[0])
		i += 1
	} else if len(v) > 0 && v[0] == '+' {
		b = append(b, v[0])
		i += 1
	}
	for ; i < len(v); i += 1 {
		if uuisd(v[i]) {
			b = append(b, v[i])
		} else {
			break
		}
	}
	return b
}

// float64 align round string;
func fars(v float64, dotleftn, dotrightn int) string {
	if dotleftn > 16 {
		dotleftn = 16
	}
	if dotrightn > 16 {
		dotrightn = 16
	}
	if math.Abs(v) >= math.Pow(10, f(dotleftn)) {
		return fmt.Sprintf("%."+strconv.Itoa(dotrightn)+"g", v)
	} else {
		nn := I(math.Log10(v))
		if nn < 0 {
			nn = 0
		}
		if nn < dotleftn-1 {
			return fmt.Sprintf("%0"+Is(dotleftn-1-nn)+"d%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", 0, v)
		} else {
			return fmt.Sprintf("%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", v)
		}
	}
}

// float4 align round string;
func f4ars(v float32, dotleftn, dotrightn int) string {
	if dotleftn > 7 {
		dotleftn = 7
	}
	if dotrightn > 7 {
		dotrightn = 7
	}
	if math.Abs(f(v)) >= math.Pow(10, f(dotleftn)) {
		return fmt.Sprintf("%."+strconv.Itoa(dotrightn)+"g", v)
	} else {
		nn := I(math.Log10(f(v)))
		if nn < 0 {
			nn = 0
		}
		if nn < dotleftn-1 {
			return fmt.Sprintf("%0"+Is(dotleftn-1-nn)+"d%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", 0, v)
		} else {
			return fmt.Sprintf("%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", v)
		}
	}
}

// float64 round to string;16位最高9007199254740992,以上单数变双数;
func frs(v float64, roundn int) string {
	if roundn > 16 {
		roundn = 16
	}
	return fmt.Sprintf("%."+strconv.Itoa(roundn)+"g", v)
}

func fround(v float64, roundn int) string {
	if roundn > 16 {
		roundn = 16
	}
	return fmt.Sprintf("%."+strconv.Itoa(roundn)+"f", v)
}

// float32 round to string;
func f4rs(v float32, roundn int) string {
	if roundn > 7 {
		roundn = 7
	}
	return fmt.Sprintf("%."+strconv.Itoa(roundn)+"g", v)
}

func fcmp(v1, v2 float64) int {
	dv := v1 - v2
	if math.Abs(dv) < math.Abs((v1+v2)/1e16) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func f4cmp(v1, v2 float32) int {
	dv := v1 - v2
	if math.Abs(f(dv)) < math.Abs(f(v1+v2)/1e7) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func fcmpn(v1, v2 float64, n int) int {
	if n > 16 {
		n = 16
	}
	dv := v1 - v2
	if math.Abs(dv) < math.Abs((v1+v2)/math.Pow10(n)) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func f4cmpn(v1, v2 float32, n int) int {
	if n > 7 {
		n = 7
	}
	dv := v1 - v2
	if math.Abs(f(dv)) < math.Abs(f(v1+v2)/math.Pow10(n)) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func fzcmp(v1, v2 z) int {
	return fcmp(zf(v1), zf(v2))
}

func f4zcmp(v1, v2 z) int {
	return f4cmp(zf4(v1), zf4(v2))
}

type keyvaler interface {
	Get(z) (z, bool)
	Ceiling(z) keyvaliter
	Floor(z) keyvaliter
}
type keyvaliter interface {
	Next() bool
	Prev() bool
	Key() z
	Val() z
}

// float get range from keyvaler;
func kvgr(kv keyvaler, prestr, vmin, vmax s) (keys, vals []z) {
	//返回是最小在前面
	if fcmp(sf(vmin), sf(vmax)) == 0 {
		key := z(prestr + s(sfz(vmin)))
		val, bok := kv.Get(key)
		if bok {
			keys = append(keys, key)
			vals = append(vals, val)
		}
		return
	} else if vmax != "" {
		//浮点字节升序排序：正数小于负数；正数部份小正数小于大正数；负数部份大负数小于小负数；0最小在最前面；
		if sf(vmax) < 0 {
			it := kv.Ceiling(z(prestr + s(sfz(vmax))))
			for it.Next() { //大的负数到小
				keyf := zf(it.Key()[len(prestr):])
				if vmin != "" && keyf < sf(vmin) {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			for i := 0; i < len(keys)/2; i += 1 {
				if len(keys)%2 == 0 {
					keys[i], keys[len(keys)/2+i] = keys[len(keys)/2+i], keys[i]
					vals[i], vals[len(vals)/2+i] = vals[len(vals)/2+i], vals[i]
				} else {
					keys[i], keys[len(keys)/2+1+i] = keys[len(keys)/2+1+i], keys[i]
					vals[i], vals[len(vals)/2+1+i] = vals[len(vals)/2+1+i], vals[i]
				}
			}
		} else {
			it := kv.Ceiling(z(prestr + s(fz(math.MaxFloat64))))
			for it != nil && it.Next() { //大负数到小
				keyf := zf(it.Key()[len(prestr):])
				if vmin != "" && keyf < sf(vmin) {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			it = kv.Floor(z(prestr + s(sfz(vmax))))
			for it != nil && it.Prev() { //大正数到小
				keyf := zf(it.Key()[len(prestr):])
				if vmin != "" && keyf < sf(vmin) {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			for i := 0; i < len(keys)/2; i += 1 {
				if len(keys)%2 == 0 {
					keys[i], keys[len(keys)/2+i] = keys[len(keys)/2+i], keys[i]
					vals[i], vals[len(vals)/2+i] = vals[len(vals)/2+i], vals[i]
				} else {
					keys[i], keys[len(keys)/2+1+i] = keys[len(keys)/2+1+i], keys[i]
					vals[i], vals[len(vals)/2+1+i] = vals[len(vals)/2+1+i], vals[i]
				}
			}
		}
	} else if vmin != "" {
		if sf(vmin) < 0 {
			it := kv.Floor(z(prestr + s(sfz(vmin))))
			for it.Prev() { //小的负数到大的
				keyf := zf(it.Key()[len(prestr):])
				if vmax != "" && keyf > sf(vmax) || keyf > 0 {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			it = kv.Ceiling(nil)
			for it != nil && it.Next() { //小的正数到大的
				keyf := zf(it.Key()[len(prestr):])
				if vmax != "" && keyf > sf(vmax) || keyf < 0 {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
		} else {
			it := kv.Floor(z(prestr + s(sfz(vmin))))
			for it.Next() { //小正数到大
				keyf := zf(it.Key()[len(prestr):])
				if vmax != "" && keyf > sf(vmax) || keyf < 0 {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
		}
	}
	return
}

func af4(a any) float32 {
	switch v := a.(type) {
	case int8:
		return f4(a.(int8))
	case int16:
		return f4(a.(int16))
	case int32:
		return f4(a.(int32))
	case int64:
		return f4(a.(int64))
	case uint8:
		return f4(a.(uint8))
	case uint16:
		return f4(a.(uint16))
	case uint32:
		return f4(a.(uint32))
	case uint64:
		return f4(a.(uint64))
	case int:
		return f4(a.(int))
	case uint:
		return f4(a.(uint))
	case float32:
		return f4(a.(float32))
	case float64:
		return f4(a.(float64))
	case bool:
		if v {
			return 1
		}
		return 0
	case string:
		return sf4(a.(string))
	case []byte:
		return zf4(v)
	default:
		dpr("type error", tn(a), a)
	}
	return 0
}

func af(a any) float64 {
	switch v := a.(type) {
	case int8:
		return f(a.(int8))
	case int16:
		return f(a.(int16))
	case int32:
		return f(a.(int32))
	case int64:
		return f(a.(int64))
	case uint8:
		return f(a.(uint8))
	case uint16:
		return f(a.(uint16))
	case uint32:
		return f(a.(uint32))
	case uint64:
		return f(a.(uint64))
	case int:
		return f(a.(int))
	case uint:
		return f(a.(uint))
	case float32:
		return f(a.(float32))
	case float64:
		return f(a.(float64))
	case bool:
		if v {
			return 1
		}
		return 0
	case string:
		return sf(a.(string))
	case []byte:
		return zf(v)
	default:
		dpr("type error", tn(a), a)
	}
	return 0
}

func numf4(a any) (float32, error) {
	switch v := a.(type) {
	case int8:
		return float32(v), nil
	case int16:
		return float32(v), nil
	case int32:
		return float32(v), nil
	case int64:
		return float32(v), nil
	case uint8:
		return float32(v), nil
	case uint16:
		return float32(v), nil
	case uint32:
		return float32(v), nil
	case uint64:
		return float32(v), nil
	case int:
		return float32(v), nil
	case uint:
		return float32(v), nil
	case float32:
		return float32(v), nil
	case float64:
		return float32(v), nil
	default:
		dpr("type error", tn(a), a)
	}
	return 0, e("undefined error", tn(a), a)
}
func numf(a any) (float64, error) {
	switch v := a.(type) {
	case int8:
		return float64(v), nil
	case int16:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case uint8:
		return float64(v), nil
	case uint16:
		return float64(v), nil
	case uint32:
		return float64(v), nil
	case uint64:
		return float64(v), nil
	case int:
		return float64(v), nil
	case uint:
		return float64(v), nil
	case float32:
		return float64(v), nil
	case float64:
		return float64(v), nil
	default:
		dpr("type error", tn(a), a)
	}
	return 0, e("undefined error", tn(a), a)
}

func numI(a any) (int, error) {
	switch v := a.(type) {
	case int8:
		return int(v), nil
	case int16:
		return int(v), nil
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	case uint8:
		return int(v), nil
	case uint16:
		return int(v), nil
	case uint32:
		return int(v), nil
	case uint64:
		return int(v), nil
	case int:
		return int(v), nil
	case uint:
		return int(v), nil
	case float32:
		return int(v), nil
	case float64:
		return int(v), nil
	default:
		dpr("type error", tn(a), a)
	}
	return 0, e("undefined error", tn(a), a)
}

func zscmp(v1, v2 any) int {
	switch v1.(type) {
	case s:
		switch v2.(type) {
		case s:
			return strings.Compare(v1.(s), v2.(s))
		case z:
			return strings.Compare(v1.(s), s(v2.(z)))
		default:
			E("type error", tn(v2))
		}
	case z:
		switch v2.(type) {
		case s:
			return bytes.Compare(v1.(z), z(v2.(s)))
		case z:
			return bytes.Compare(v1.(z), v2.(z))
		default:
			E("type error", tn(v2))
		}
	default:
		E("type error", tn(v1))
	}
	return 0
}

func scmp(v1, v2 s) int {
	return strings.Compare(v1, v2)
}

func zcmp(v1, v2 z) int {
	return bytes.Compare(v1, v2)
}

// human size
func sihu(siz any) string {
	var size = af(siz)
	if size < 1024 {
		return fars(f(u(size)), 3, 2) + "BS"
	} else if size < 1024*1024 {
		return fars(float64(size)/1024, 3, 2) + "KB"
	} else if size < 1024*1024*1024 {
		return fars(float64(size)/(1024*1024), 3, 2) + "MB"
	} else if size < 1024*1024*1024*1024 {
		return fars(float64(size)/(1024*1024*1024), 3, 2) + "GB"
	} else if size < 1024*1024*1024*1024*1024 {
		return fars(float64(size)/(1024*1024*1024*1024), 3, 2) + "TB"
	} else if size < 1024*1024*1024*1024*1024*1024 {
		return fars(float64(size)/(1024*1024*1024*1024*1024), 3, 2) + "PB"
	} else {
		return fars(float64(size)/(1024*1024*1024*1024*1024*1024), 3, 2) + "EB"
	}
}

// regex new;
func rx(s0 s) *regexp.Regexp {
	return regexp.MustCompile(s0)
}

// month to int;
func monI(s0 s) int {
	switch s0 {
	case "Jan", "January":
		return 1
	case "Feb", "February":
		return 2
	case "Mar", "March":
		return 3
	case "Apr", "April":
		return 4
	case "May":
		return 5
	case "Jun", "June":
		return 6
	case "Jul", "July":
		return 7
	case "Aug", "August":
		return 8
	case "Sep", "September":
		return 9
	case "Oct", "October":
		return 10
	case "Nov", "November":
		return 11
	case "Dec", "December":
		return 12
	default:
		E("month word error", s0)
	}
	return -1
}

// int value occupy bits;
func Ibin(size I) I {
	if size == 0 {
		return 0
	}
	return I(math.Ceil(math.Log2(float64(size))))
}

// uint value occupy bits;
func Ubin(size U) U {
	if size == 0 {
		return 0
	}
	return U(math.Ceil(math.Log2(float64(size))))
}

// int64 value occupy bits;
func dbin(size d) d {
	if size == 0 {
		return 0
	}
	return d(math.Ceil(math.Log2(float64(size))))
}

// uint64 value occupy bits;
func ubin(size u) u {
	if size == 0 {
		return 0
	}
	return u(math.Ceil(math.Log2(float64(size))))
}

// 数值最大bit位数
func nbin[T Number](size T) T {
	if size == 0 {
		return 0
	}
	return T(math.Ceil(math.Log2(float64(size))))
}

// int value occupy bits;
func Istep(size, maxstep int) int {
	return int(ustep(u(size), u(maxstep)))
}

// uint value occupy bits;
func Ustep(size, maxstep uint) uint {
	return uint(ustep(u(size), u(maxstep)))
}

// int64 value occupy bits;
func dstep(size, maxstep int64) int64 {
	return int64(ustep(u(size), u(maxstep)))
}

// number ste0 value by template;
func numstep[T Number](size, maxstep T) T {
	return T(ustep(u(size), u(maxstep)))
}

// value numstep ceilling value;maxstep best 4096;
func ustep(size, maxstep uint64) uint64 {
	/*
	   256kb-512	1024 2048 4096 8192 16384 32768 65536 131076   256KB 512KB   1MB      2MB
	   512-8			2         4        8       16      32       64       128      256        512         1024      2048   4096
	                        512  512    512   512    512     512     512      512        512    8开始到512 3500个   8开始到4KB 5000个
	*/
	if maxstep == 0 || maxstep > 4096 {
		maxstep = 4096
	}
	sizbitcnt := ubin(size)
	switch sizbitcnt {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		if size%8 == 0 {
			return size
		} else {
			return size + 8 - size%8
		}
	case 14:
		if size%16 == 0 {
			return size
		} else {
			return size + 16 - size%16
		}
	case 15:
		if size%32 == 0 {
			return size
		} else {
			return size + 32 - size%32
		}
	case 16:
		if size%64 == 0 {
			return size
		} else {
			return size + 64 - size%64
		}
	case 17:
		if size%128 == 0 {
			return size
		} else {
			return size + 128 - size%128
		}
	case 18:
		if size%256 == 0 {
			return size
		} else {
			return size + 256 - size%256
		}
	case 19:
		if size%512 == 0 {
			return size
		} else {
			return size + 512 - size%512
		}
	case 20:
		if maxstep < 1024 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%1024 == 0 {
				return size
			} else {
				return size + 1024 - size%1024
			}
		}
	case 21:
		if maxstep < 2048 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%2048 == 0 {
				return size
			} else {
				return size + 2048 - size%2048
			}
		}
	case 22:
		if maxstep < 4096 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%4096 == 0 {
				return size
			} else {
				return size + 4096 - size%4096
			}
		}
	case 23:
		if maxstep < 8192 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%8192 == 0 {
				return size
			} else {
				return size + 8192 - size%8192
			}
		}
	case 24:
		if maxstep < 16384 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%16384 == 0 {
				return size
			} else {
				return size + 16384 - size%16384
			}
		}
	default:
		if size%maxstep == 0 {
			return size
		} else {
			return size + maxstep - size%maxstep
		}
	}
}

func zfill(b []byte, c byte) []byte {
	for i := 0; i < len(b); i += 1 {
		b[i] = c
	}
	return b
}

// bytes to zero from bitpos;
func zzero(b []byte, bitpos int64) []byte {
	b[bitpos/8] &= ^uint8(0) << (8 - bitpos%8)
	for i := bitpos/8 + 1; i < led(b); i += 1 {
		b[i] = 0
	}
	return b
}

// len int64
func led(a any) int64 {
	return d(reflect.ValueOf(a).Len())
}

// len float64
func lef(a any) float64 {
	return f(reflect.ValueOf(a).Len())
}

// len float32
func lef4(a any) float32 {
	return f4(reflect.ValueOf(a).Len())
}

// len int32
func led4(a any) int32 {
	return d4(reflect.ValueOf(a).Len())
}

// len int16
func led2(a any) int16 {
	return d2(reflect.ValueOf(a).Len())
}

// len uint64
func leu(a any) uint64 {
	return u(reflect.ValueOf(a).Len())
}

// len uint32
func leu4(a any) uint32 {
	return u4(reflect.ValueOf(a).Len())
}

// len uint16
func leu2(a any) uint16 {
	return u2(reflect.ValueOf(a).Len())
}

func leI(b any) int {
	return I(reflect.ValueOf(b).Len())
}

func leU(b any) uint {
	return U(reflect.ValueOf(b).Len())
}

func Ibytes() int {
	var v I
	return reflect.TypeOf(v).Bits() / 8
}

func Ubytes() int {
	var v U
	return reflect.TypeOf(v).Bits() / 8
}

// integer divide ceiling;
func idc(u, b int) int {
	if u%b == 0 {
		return u / b
	} else {
		return u/b + 1
	}
}

// integer divisor ceiling;
func IDivisorCeil(u, b int) int {
	if u%b == 0 {
		return u
	} else {
		return (u/b + 1) * b
	}
}

// integer divisor ceiling;
func UDivisorCeil(u, b uint) uint {
	if u%b == 0 {
		return u
	} else {
		return (u/b + 1) * b
	}
}

// integer divisor ceiling;
func dDivisorCeil(u, b int64) int64 {
	if u%b == 0 {
		return u
	} else {
		return (u/b + 1) * b
	}
}

// integer divisor ceiling;
func uDivisorCeil(u, b uint64) uint64 {
	if u%b == 0 {
		return u
	} else {
		return (u/b + 1) * b
	}
}

// integer divide ceiling;
func IDivCeil(u, b int) int {
	if u%b == 0 {
		return u / b
	} else {
		return u/b + 1
	}
}

// integer divide ceiling;
func UDivCeil(u, b uint) uint {
	if u%b == 0 {
		return u / b
	} else {
		return u/b + 1
	}
}

// integer divide ceiling;
func dDivCeil(u, b int64) int64 {
	if u%b == 0 {
		return u / b
	} else {
		return u/b + 1
	}
}

// integer divide ceiling;
func uDivCeil(u, b uint64) uint64 {
	if u%b == 0 {
		return u / b
	} else {
		return u/b + 1
	}
}

// integer divide ceiling;
func udc(u, b uint64) uint64 {
	if u%b == 0 {
		return u / b
	} else {
		return u/b + 1
	}
}

// is integer;
func isI(b any) bool {
	switch v := b.(type) {
	case uint8, uint16, uint32, uint64, uint, int8, int16, int32, int64, int:
		return true
	case float32:
		if v <= float32(Ima) && v >= float32(Imi) {
			return true
		}
		return false
	case float64:
		if v <= float64(Ima) && v >= float64(Imi) {
			return true
		}
		return false
	case s:
		if len(v) == 0 {
			return false
		}
		i := 0
		if v[i] == '-' && isd(v[i+1]) {
			i += 1
		}
		if isd(v[i+1]) {
			for ; i < len(v); i += 1 {
				if isd(v[i]) == false {
					return false
				}
			}
			return true
		}
		return false
	case z:
		if len(v) == 0 {
			return false
		}
		i := 0
		if v[i] == '-' && isd(v[i+1]) {
			i += 1
		}
		if isd(v[i+1]) {
			for ; i < len(v); i += 1 {
				if isd(v[i]) == false {
					return false
				}
			}
			return true
		}
		return false
	default:
		return false
	}
	return false
}

// is in int range=rg;
func isinrgI(b any, beg, ed int) bool {
	switch v := b.(type) {
	case uint8:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case uint16:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case uint32:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case uint64:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case uint:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int8:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int16:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int32:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int64:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case float32:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case float64:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case bool:
		if v {
			if 1 >= beg && 1 <= ed {
				return true
			}
		} else {
			if 0 >= beg && 0 <= ed {
				return true
			}
		}
	case s:
		if len(v) == 0 {
			return false
		}
		i := 0
		if v[i] == '-' && isd(v[i+1]) {
			i += 1
		}
		if isd(v[i+1]) {
			for ; i < len(v); i += 1 {
				if isd(v[i]) == false {
					return false
				}
			}
			va := sI(v)
			if I(va) >= beg && I(va) <= ed {
				return true
			}
			return false
		}
		return false
	case z:
		if len(v) == 0 {
			return false
		}
		i := 0
		if v[i] == '-' && isd(v[i+1]) {
			i += 1
		}
		if isd(v[i+1]) {
			for ; i < len(v); i += 1 {
				if isd(v[i]) == false {
					return false
				}
			}
			va := sI(s(v))
			if I(va) >= beg && I(va) <= ed {
				return true
			}
			return false
		}
		return false
	default:
		return false
	}
	return false
}

// is unsigned integer;
func isuni(b any) bool {
	switch v := b.(type) {
	case uint8, uint16, uint32, uint64, uint:
		return true
	case int8:
		if v > 0 {
			return true
		}
	case int16:
		if v > 0 {
			return true
		}
	case int32:
		if v > 0 {
			return true
		}
	case int64:
		if v > 0 {
			return true
		}
	case int:
		if v > 0 {
			return true
		}
	case s:
		if len(v) == 0 {
			return false
		}
		for i := 0; i < len(v); i += 1 {
			if isd(v[i]) == false {
				return false
			}
		}
		return true
	case z:
		if len(v) == 0 {
			return false
		}
		for i := 0; i < len(v); i += 1 {
			if isd(v[i]) == false {
				return false
			}
		}
		return true
	default:
		return false
	}
	return false
}

// is in range=rg;
func isinrgU(b any, beg, ed uint) bool {
	switch v := b.(type) {
	case uint8:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case uint16:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case uint32:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case uint64:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case uint:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int8:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int16:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int32:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int64:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case float32:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case float64:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case bool:
		if v {
			if 1 >= beg && 1 <= ed {
				return true
			}
		} else {
			if 0 >= beg && 0 <= ed {
				return true
			}
		}
	case s:
		if len(v) == 0 {
			return false
		}
		for i := 0; i < len(v); i += 1 {
			if isd(v[i]) == false {
				return false
			}
		}
		va := sU(v)
		if U(va) >= beg && U(va) <= ed {
			return true
		}
		return false
	case z:
		if len(v) == 0 {
			return false
		}
		for i := 0; i < len(v); i += 1 {
			if isd(v[i]) == false {
				return false
			}
		}
		va := sU(s(v))
		if U(va) >= beg && U(va) <= ed {
			return true
		}
		return false
	default:
		return false
	}
	return false
}

// is number 2343.324324 32434.23434**324324 2343.23434*10**2344324;
func isnum(b any) bool {
	switch v := b.(type) {
	case int8, uint8, int16, uint16, int32, uint32, int64, uint64, int, uint, float64, float32:
		return true
	case s:
		n := 0
		for _, b := range v {
			if b >= '0' && b <= '9' {
				n += 1
			}
		}
		if n > 0 {
			return true
		}
	case z:
		switch len(v) {
		case 1:
			return true
		case 2:
			return true
		case 4:
			return true
		case 8:
			return true
		}
		return false
	default:
		E("未知数据类型", tn(v))
	}
	return false
}

// is in range;
func isinrgf(b any, beg, ed float64) bool {
	switch v := b.(type) {
	case int8:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint8:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case int16:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint16:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case int32:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint32:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case int64:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint64:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case int:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case float64:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case float32:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case s:
		va, _, bok := parseNum(z(v), 0)
		if float64(va) >= beg && float64(va) <= ed {
			return true
		}
		return bok
	case z:
		va, _, bok := parseNum(z(v), 0)
		if float64(va) >= beg && float64(va) <= ed {
			return true
		}
		return bok
	default:
		E("未知数据类型", tn(v))
	}
	return false
}

func isMonthDay(in any, year, month int) bool {
	monthdaymax := -1
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		monthdaymax = 31
	case 4, 6, 9, 11:
		monthdaymax = 30
	case 2:
		if year > 0 {
			if year%4 == 0 && year%100 != 0 {
				monthdaymax = 29
			} else if year%400 == 0 {
				monthdaymax = 29
			} else {
				monthdaymax = 28
			}
		}
	}
	switch v := in.(type) {
	case int8:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint8:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case int16:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint16:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case int32:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint32:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case int64:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint64:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case int:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case float64:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case float32:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case s:
		va, _, bok := parseNum(z(v), 0)
		if bok && int(va) >= 1 && int(va) <= 31 {
			if monthdaymax != -1 {
				if int(va) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case z:
		va, _, bok := parseNum(z(v), 0)
		if bok && int(va) >= 1 && int(va) <= 31 {
			if monthdaymax != -1 {
				if int(va) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	default:
		E("未知数据类型", tn(v))
	}
	return false
}

// uint8 to sting;
func uusz(v any) []byte {
	return z(uus(v))
}

// uint64 to string;
func uus(v any) string {
	return strconv.FormatUint(nuuu(v), 10)
}

// byte left set value;
func uuls(ob byte, leftcnt int, val byte) byte {
	return ((ob << leftcnt) >> leftcnt) | (val << (8 - leftcnt))
}

// byte left get value;
func uulg(ob byte, leftcnt int) byte {
	return ob >> (8 - leftcnt)
}

// byte right set value;
func uurs(ob byte, rightcnt int, val byte) byte {
	return ((ob >> rightcnt) << rightcnt) | val
}

// byte right get value;
func uurg(ob byte, rightcnt int) byte {
	return ob << (8 - rightcnt) >> (8 - rightcnt)
}

// byte middle set value left start;
func uums(oldbyte byte, start, end int, val byte) byte {
	//val=val<<(8-(end-start))>>(8-(end-start))//清楚多余位;
	return (oldbyte &^ (((1 << (end - start)) - 1) << (8 - end))) | (val << (8 - end))
}

// byte middle get value left start;
func uumg(inbyte byte, start, end int) byte {
	return inbyte & (((1 << (end - start)) - 1) << (8 - end))
}

// byte funcs
func uuh(b byte) string {
	return fmt.Sprintf("%02x", b)
}

// byte is digits
func uuisd(b byte) bool {
	if b >= '0' && b <= '9' {
		return true
	}
	return false
}

// byte=uu is alpha
func uuisa(b byte) bool {
	if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// byte is lower=lo
func uuislo(b byte) bool {
	if b >= 'a' && b <= 'z' {
		return true
	}
	return false
}

// byte is upper=up
func uuisup(b byte) bool {
	if b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// byte is punct=pt
func uuispt(b byte) bool {
	if b >= ' ' && b < 127 && !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return true
	}
	return false
}

// byte is alpha digit=an
func uuisad(b byte) bool {
	if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return false
	}
	return true
}

// rune=ru is digits
func ruisd(b rune) bool {
	if b >= '0' && b <= '9' {
		return true
	}
	return false
}

// byte=uu is alpha
func ruisa(b rune) bool {
	if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// byte is lower=lo
func ruislo(b rune) bool {
	if b >= 'a' && b <= 'z' {
		return true
	}
	return false
}

// byte is upper=up
func ruisup(b rune) bool {
	if b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// byte is punct=pt
func ruispt(b rune) bool {
	if b >= ' ' && b < 127 && !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return true
	}
	return false
}

// byte is alpha digit=an
func ruisad(b rune) bool {
	if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return false
	}
	return true
}

// bytes is alpha;
func zisa(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return true
}

// bytes is lower
func zislo(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= 'a' && b <= 'z') {
			return true
		}
	}
	return false
}

// bytes is upper
func zisup(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return true
}

// bytes is digits seporate by byte
func zisdsb(bs []byte, sep byte) bool {
	if len(bs) == 0 {
		return false
	}
	for bi, b := range bs {
		if !(b >= '0' && b <= '9') {
			if bi > 0 && b == sep && bi+1 < len(bs) && uuisd(bs[bi+1]) {
				i := bi + 2
				for ; i < len(bs); i += 1 {
					if !(b >= '0' && b <= '9') {
						return false
					}
				}
				if i == len(bs) {
					return true
				}
			}
			return false
		}
	}
	return true
}

// is bytes puncts
func zispt(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= ' ' && b < 127 && !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z')) {
			return false
		}
	}
	return true
}

// is bytes digits
func zisd(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9') {
			return false
		}
	}
	return true
}

// bytes is alpha number;
func zisan(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return true
}

// bytes is hex;
func zish(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F') {
			return false
		}
	}
	return true
}

// any to int;
func aI(a any) int {
	var s string
	switch v := a.(type) {
	case int:
		return I(v)
	case int8:
		return I(v)
	case int16:
		return I(v)
	case int32:
		return I(v)
	case int64:
		return I(v)
	case uint:
		return I(v)
	case uint8:
		return I(v)
	case uint16:
		return I(v)
	case uint32:
		return I(v)
	case uint64:
		return I(v)
	case float32:
		return I(v)
	case float64:
		return I(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zI(v)
	case string:
		s = string(a.(string))
	default:
		E("unsupport type", tn(a))
	}
	i := 0
	if s[i] == '-' || s[i] == '+' {
		i += 1
		if i < len(s) && !(s[i+1] >= '0' && s[i+1] <= '9') {
			return 0
		}
	}
	for ; i < len(s); i++ {
		if !(s[i] >= '0' && s[i] <= '9') {
			if s[i] == '.' {
				i += 1
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s); i++ {
						if !(s[i] >= '0' && s[i] <= '9') {
							break
						}
					}
				} else {
					i -= 1
				}
			}
			if s[i] == 'e' || s[i] == 'E' {
				i += 1
				if s[i] == '-' || s[i] == '+' {
					i += 1
				}
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s); i++ {
						if !(s[i] >= '0' && s[i] <= '9') {
							break
						}
					}
				} else {
					i -= 1
					if s[i] == '-' || s[i] == '+' {
						i -= 1
					}
				}
			}
			break
		}
	}
	if strings.Index(s[:i], "e") == -1 && strings.Index(s[:i], "E") == -1 {
		i64, i64e := strconv.ParseInt(s[:i], 10, 64)
		if i64e == nil {
			return int(i64)
		}
	} else {
		f64, f64e := strconv.ParseFloat(s[:i], 64)
		if f64e == nil {
			return int(f64)
		}
	}
	return 0
}

// any to uint;
func aU(a any) uint {
	switch v := a.(type) {
	case int:
		return U(v)
	case int8:
		return U(v)
	case int16:
		return U(v)
	case int32:
		return U(v)
	case int64:
		return U(v)
	case uint:
		return U(v)
	case uint8:
		return U(v)
	case uint16:
		return U(v)
	case uint32:
		return U(v)
	case uint64:
		return U(v)
	case float32:
		return U(v)
	case float64:
		return U(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zU(v)
	case string:
		return sU(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to uint64;
func au(a any) uint64 {
	switch v := a.(type) {
	case int:
		return u(v)
	case int8:
		return u(v)
	case int16:
		return u(v)
	case int32:
		return u(v)
	case int64:
		return u(v)
	case uint:
		return u(v)
	case uint8:
		return u(v)
	case uint16:
		return u(v)
	case uint32:
		return u(v)
	case uint64:
		return u(v)
	case float32:
		return u(v)
	case float64:
		return u(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zu(v)
	case string:
		return su(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to int64;
func ad(a any) int64 {
	switch v := a.(type) {
	case int:
		return d(v)
	case int8:
		return d(v)
	case int16:
		return d(v)
	case int32:
		return d(v)
	case int64:
		return d(v)
	case uint:
		return d(v)
	case uint8:
		return d(v)
	case uint16:
		return d(v)
	case uint32:
		return d(v)
	case uint64:
		return d(v)
	case float32:
		return d(v)
	case float64:
		return d(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zd(v)
	case string:
		return sd(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to uint32;
func au4(a any) uint32 {
	switch v := a.(type) {
	case int:
		return u4(v)
	case int8:
		return u4(v)
	case int16:
		return u4(v)
	case int32:
		return u4(v)
	case int64:
		return u4(v)
	case uint:
		return u4(v)
	case uint8:
		return u4(v)
	case uint16:
		return u4(v)
	case uint32:
		return u4(v)
	case uint64:
		return u4(v)
	case float32:
		return u4(v)
	case float64:
		return u4(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zu4(v)
	case string:
		return su4(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to int32;
func ad4(a any) int32 {
	switch v := a.(type) {
	case int:
		return d4(v)
	case int8:
		return d4(v)
	case int16:
		return d4(v)
	case int32:
		return d4(v)
	case int64:
		return d4(v)
	case uint:
		return d4(v)
	case uint8:
		return d4(v)
	case uint16:
		return d4(v)
	case uint32:
		return d4(v)
	case uint64:
		return d4(v)
	case float32:
		return d4(v)
	case float64:
		return d4(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zd4(v)
	case string:
		return sd4(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to uint16;
func au2(a any) uint16 {
	switch v := a.(type) {
	case int:
		return u2(v)
	case int8:
		return u2(v)
	case int16:
		return u2(v)
	case int32:
		return u2(v)
	case int64:
		return u2(v)
	case uint:
		return u2(v)
	case uint8:
		return u2(v)
	case uint16:
		return u2(v)
	case uint32:
		return u2(v)
	case uint64:
		return u2(v)
	case float32:
		return u2(v)
	case float64:
		return u2(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zu2(v)
	case string:
		return su2(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to int32;
func ad2(a any) int16 {
	switch v := a.(type) {
	case int:
		return d2(v)
	case int8:
		return d2(v)
	case int16:
		return d2(v)
	case int32:
		return d2(v)
	case int64:
		return d2(v)
	case uint:
		return d2(v)
	case uint8:
		return d2(v)
	case uint16:
		return d2(v)
	case uint32:
		return d2(v)
	case uint64:
		return d2(v)
	case float32:
		return d2(v)
	case float64:
		return d2(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zd2(v)
	case string:
		return sd2(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to uint8;
func auu(a any) uint8 {
	switch v := a.(type) {
	case int:
		return uu(v)
	case int8:
		return uu(v)
	case int16:
		return uu(v)
	case int32:
		return uu(v)
	case int64:
		return uu(v)
	case uint:
		return uu(v)
	case uint8:
		return uu(v)
	case uint16:
		return uu(v)
	case uint32:
		return uu(v)
	case uint64:
		return uu(v)
	case float32:
		return uu(v)
	case float64:
		return uu(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zuu(v)
	case string:
		return suu(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to int8;
func add(a any) int8 {
	switch v := a.(type) {
	case int:
		return dd(v)
	case int8:
		return dd(v)
	case int16:
		return dd(v)
	case int32:
		return dd(v)
	case int64:
		return dd(v)
	case uint:
		return dd(v)
	case uint8:
		return dd(v)
	case uint16:
		return dd(v)
	case uint32:
		return dd(v)
	case uint64:
		return dd(v)
	case float32:
		return dd(v)
	case float64:
		return dd(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zdd(v)
	case string:
		return sdd(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

func zf(k z) float64 {
	switch len(k) {
	case 1:
		return f(k[0])
	case 2:
		return f(binary.BigEndian.Uint16(k[:2]))
	case 4:
		return f(math.Float32frombits(binary.BigEndian.Uint32(k[:4])))
	case 8:
		return math.Float64frombits(binary.BigEndian.Uint64(k[:8]))
	default:
		E("unsupport bytes to float64", k)
	}
	return 00
}

func zf4(k z) float32 {
	return f4(zf(k))
}

func fz(f float64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 8))
	}
	fu := math.Float64bits(f)
	binary.BigEndian.PutUint64(buf[0][:8], fu)
	return buf[0][:8]
}

func f4z(f float32, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 4))
	}
	fu := math.Float32bits(f)
	binary.BigEndian.PutUint32(buf[0][:4], fu)
	return buf[0][:4]
}

// bytes little endian uint64
func zleu(k z) uint64 {
	return binary.LittleEndian.Uint64(k[:8])
}

// bytes big endian uint64
func zbeu(k z) uint64 {
	return binary.BigEndian.Uint64(k[:8])
}

// bytes little endian uint32
func zleu4(k z) uint32 {
	return binary.LittleEndian.Uint32(k[:4])
}

// bytes big endian uint32
func zbeu4(k z) uint32 {
	return binary.BigEndian.Uint32(k[:4])
}

// bytes little endian uint16
func zleu2(k z) uint16 {
	return binary.LittleEndian.Uint16(k[:2])
}

// bytes big endian uint16
func zbeu2(k z) uint16 {
	return binary.BigEndian.Uint16(k[:2])
}

// uint64 little endian bytes
func ulez(d8 any, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 8))
	}
	binary.LittleEndian.PutUint64(buf[0][:8], au(d8))
	return buf[0][:8]
}

// uint64 big endian bytes
func ubez(d8 any, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 8))
	}
	binary.BigEndian.PutUint64(buf[0][:8], au(d8))
	return buf[0][:8]
}

// uint32 little endian bytes
func u4lez(d8 any, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 4))
	}
	binary.LittleEndian.PutUint32(buf[0][:4], au4(d8))
	return buf[0][:4]
}

// uint32 big endian bytes
func u4bez(d8 any, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 4))
	}
	binary.BigEndian.PutUint32(buf[0][:4], au4(d8))
	return buf[0][:4]
}

// uint16 little endian bytes
func u2lez(d8 any, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 2))
	}
	binary.LittleEndian.PutUint16(buf[0][:2], au2(d8))
	return buf[0][:2]
}

// uint16 big endian bytes
func u2bez(d8 any, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 2))
	}
	binary.BigEndian.PutUint16(buf[0][:2], au2(d8))
	return buf[0][:2]
}

// int64 abs
func dabs(v any) d {
	out := ad(v)
	if out < 0 {
		return -out
	}
	return out
}
func d4abs(v any) d4 {
	out := ad4(v)
	if out < 0 {
		return -out
	}
	return out
}
func d2abs(v any) d2 {
	out := ad2(v)
	if out < 0 {
		return -out
	}
	return out
}
func ddabs(v any) dd {
	out := add(v)
	if out < 0 {
		return -out
	}
	return out
}

func Iabs(v any) I {
	out := aI(v)
	if out < 0 {
		return -out
	}
	return out
}
func f4abs(v f4) f4 {
	return f4(math.Abs(f(v)))
}
func fabs(v f) f {
	return math.Abs(v)
}

// bool to bytes
func boz(b bool) z {
	if b {
		return []byte{1}
	} else {
		return []byte{0}
	}
}

// bool to string to bytes
func bosz(b bool) z {
	if b {
		return z("true")
	} else {
		return z("false")
	}
}

// bytes big endian to uint64
func zu(k z) uint64 {
	switch len(k) {
	case 1:
		return u(k[0])
	case 2:
		return u(binary.BigEndian.Uint16(k))
	case 4:
		return u(binary.BigEndian.Uint32(k))
	case 8:
		return u(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to uint32
func zu4(k z) uint32 {
	switch len(k) {
	case 1:
		return u4(k[0])
	case 2:
		return u4(binary.BigEndian.Uint16(k))
	case 4:
		return u4(binary.BigEndian.Uint32(k))
	case 8:
		return u4(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to uint16
func zu2(k z) uint16 {
	switch len(k) {
	case 1:
		return u2(k[0])
	case 2:
		return u2(binary.BigEndian.Uint16(k))
	case 4:
		return u2(binary.BigEndian.Uint32(k))
	case 8:
		return u2(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to uint8
func zuu(k z) uint8 {
	switch len(k) {
	case 1:
		return uu(k[0])
	case 2:
		return uu(binary.BigEndian.Uint16(k))
	case 4:
		return uu(binary.BigEndian.Uint32(k))
	case 8:
		return uu(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int64
func zd(k z) int64 {
	switch len(k) {
	case 1:
		return d(k[0])
	case 2:
		return d(binary.BigEndian.Uint16(k))
	case 4:
		return d(binary.BigEndian.Uint32(k))
	case 8:
		return d(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int32
func zd4(k z) int32 {
	switch len(k) {
	case 1:
		return d4(k[0])
	case 2:
		return d4(binary.BigEndian.Uint16(k))
	case 4:
		return d4(binary.BigEndian.Uint32(k))
	case 8:
		return d4(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int16
func zd2(k z) int16 {
	switch len(k) {
	case 1:
		return d2(k[0])
	case 2:
		return d2(binary.BigEndian.Uint16(k))
	case 4:
		return d2(binary.BigEndian.Uint32(k))
	case 8:
		return d2(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int8
func zdd(k z) int8 {
	switch len(k) {
	case 1:
		return dd(k[0])
	case 2:
		return dd(binary.BigEndian.Uint16(k))
	case 4:
		return dd(binary.BigEndian.Uint32(k))
	case 8:
		return dd(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int
func zI(k z) int {
	switch len(k) {
	case 1:
		return I(k[0])
	case 2:
		return I(binary.BigEndian.Uint16(k))
	case 4:
		return I(binary.BigEndian.Uint32(k))
	case 8:
		return I(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

func Iz(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, unsafe.Sizeof([1]int{})))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		binary.BigEndian.PutUint32(buf[0][:8], u4(iv))
		return buf[0][:4]
	case 8:
		binary.BigEndian.PutUint64(buf[0][:8], u(iv))
		return buf[0][:8]
	default:
		E("unknown int size")
	}
	return nil
}

// bytes big endian to uint
func zU(k z) uint {
	switch len(k) {
	case 1:
		return U(k[0])
	case 2:
		return U(binary.BigEndian.Uint16(k))
	case 4:
		return U(binary.BigEndian.Uint32(k))
	case 8:
		return U(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

func Uz(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, unsafe.Sizeof([1]uint{})))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		binary.BigEndian.PutUint32(buf[0][:8], u4(iv))
		return buf[0][:4]
	case 8:
		binary.BigEndian.PutUint64(buf[0][:8], u(iv))
		return buf[0][:8]
	default:
		E("unknown int size")
	}
	return nil
}

func dz(a any, buf ...z) z {
	return ubez(a, buf...)
}

func d4z(a any, buf ...z) z {
	return u4bez(a, buf...)
}

func d2z(a any, buf ...z) z {
	return u2bez(a, buf...)
}

func uz(a any, buf ...z) z {
	return ubez(a, buf...)
}

func u4z(a any, buf ...z) z {
	return u4bez(a, buf...)
}

func u2z(a any, buf ...z) z {
	return u2bez(a, buf...)
}

// any to bytes;
func az(v any, buf ...z) z {
	switch v.(type) {
	case bool:
		if v.(bool) {
			return z("true")
		}
		return z("false")
	case int:
		return Iz(v.(int), buf...)
	case int8:
		return z{byte(v.(int8))}
	case int16:
		return d2z(v.(int16), buf...)
	case int32:
		return d4z(v.(int32), buf...)
	case int64:
		return dz(v.(int64), buf...)
	case uint:
		return Uz(v.(uint), buf...)
	case uint8:
		return z{byte(v.(uint8))}
	case uint16:
		return u2z(v.(uint16), buf...)
	case uint32:
		return u4z(v.(uint32), buf...)
	case uint64:
		return uz(v.(uint64), buf...)
	case float32:
		return f4z(v.(float32), buf...)
	case float64:
		return fz(v.(float64), buf...)
	case string:
		return z(v.(s))
	case z:
		return z(v.(z))
	default:
		var bf *bytes.Buffer
		if len(buf) > 0 {
			bf = bytes.NewBuffer(buf[0][:cap(buf[0])])
		} else {
			bf = bytes.NewBuffer(nil)
		}
		je := gob.NewEncoder(bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic("unknown type " + reflect.TypeOf(v).String())
		}
	}
	return nil
}
func asz(v any) (z0 z) {
	return z(as(v))
}

// any to string;
func as(v any) (s0 s) {
	switch vv := v.(type) {
	case uint:
		return fmt.Sprintf("%d", v.(uint))
	case uint8:
		return fmt.Sprintf("%d", v.(uint8))
	case uint16:
		return fmt.Sprintf("%d", v.(uint16))
	case uint32:
		return fmt.Sprintf("%d", v.(uint32))
	case uint64:
		return fmt.Sprintf("%d", v.(uint64))
	case int:
		return fmt.Sprintf("%d", v.(int))
	case int8:
		return fmt.Sprintf("%d", v.(int8))
	case int16:
		return fmt.Sprintf("%d", v.(int16))
	case int32:
		return fmt.Sprintf("%d", v.(int32))
	case int64:
		return fmt.Sprintf("%d", v.(int64))
	case float32:
		return fmt.Sprintf("%g", v.(float32))
	case float64:
		return fmt.Sprintf("%g", v.(float64))
	case bool:
		if v.(bool) {
			return "true"
		}
		return "false"
	case []byte:
		out := []byte("[]byte{")
		for vi, v := range vv {
			if vi > 0 {
				out = append(out, ',')
			}
			out = append(out, z(uus(v))...)
		}
		out = append(out, '}')
		return s(out)
	case string:
		return v.(string)
	case error:
		return vv.Error()
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("%p%#v", v, v)
	}
	return ""
}

// z to any template
func zat[T any](b []byte) (ov T) {
	var v T
	switch any(v).(type) {
	case int:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case uint:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case int8:
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case uint8:
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case int16:
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case uint16:
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case int32:
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case uint32:
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case int64:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case uint64:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case float32:
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(u)))
			return ov
		}
	case float64:
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(u))
			return ov
		}
	case string:
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case []uint8:
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func z2I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 16))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz2(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 2))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 16, u(iv))
		return buf[0][:2]
	default:
		E("unknown int size")
	}
	return nil

}

func z3I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 24))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz3(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 3))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 24, u(iv))
		return buf[0][:3]
	default:
		E("unknown int size")
	}
	return nil

}

func z4I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 32))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz4(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 4))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 32, u(iv))
		return buf[0][:4]
	default:
		E("unknown int size")
	}
	return nil
}

func z5I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 40))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz5(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 5))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 40, u(iv))
		return buf[0][:5]
	default:
		E("unknown int size")
	}
	return nil

}

func z6I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 48))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz6(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 6))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 48, u(iv))
		return buf[0][:6]
	default:
		E("unknown int size")
	}
	return nil

}

func z7I(k z) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 56))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz7(iv int, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 7))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 56, u(iv))
		return buf[0][:7]
	default:
		E("unknown int size")
	}
	return nil

}

func z2U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 16))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz2(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 2))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 16, u(iv))
		return buf[0][:2]
	default:
		E("unknown uint size")
	}
	return nil

}

func z3U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 24))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz3(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 3))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 24, u(iv))
		return buf[0][:3]
	default:
		E("unknown uint size")
	}
	return nil

}

func z4U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 32))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz4(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 4))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 32, u(iv))
		return buf[0][:4]
	default:
		E("unknown uint size")
	}
	return nil

}

func z5U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 40))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz5(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 5))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 40, u(iv))
		return buf[0][:5]
	default:
		E("unknown uint size")
	}
	return nil

}

func z6U(k z) int {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 48))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz6(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 6))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 48, u(iv))
		return buf[0][:6]
	default:
		E("unknown uint size")
	}
	return nil

}

func z7U(k z) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 56))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz7(iv uint, buf ...z) z {
	if buf == nil {
		buf = append(buf, make(z, 7))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 56, u(iv))
		return buf[0][:7]
	default:
		E("unknown uint size")
	}
	return nil
}

func z2d(k z) int64 {
	return d(zgu(k, 0, 16))
}

func dz2(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 2))
	}
	zsu(buf[0], 0, 16, u(dv))
	return buf[0][:2]
}

func z3d(k z) int64 {
	return d(zgu(k, 0, 24))
}

func dz3(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 3))
	}
	zsu(buf[0], 0, 24, u(dv))
	return buf[0][:3]
}

func z4d(k z) int64 {
	return d(zgu(k, 0, 32))
}

func dz4(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 4))
	}
	zsu(buf[0], 0, 32, u(dv))
	return buf[0][:4]
}

func z5d(k z) int64 {
	return d(zgu(k, 0, 40))
}

func dz5(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 5))
	}
	zsu(buf[0], 0, 40, u(dv))
	return buf[0][:5]
}

func z6d(k z) int64 {
	return d(zgu(k, 0, 48))
}

func dz6(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 6))
	}
	zsu(buf[0], 0, 48, u(dv))
	return buf[0][:6]
}

func z7d(k z) int64 {
	return d(zgu(k, 0, 56))
}

func dz7(dv int64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 7))
	}
	zsu(buf[0], 0, 56, u(dv))
	return buf[0][:7]
}

func z5u(k z) uint64 {
	return u(zgu(k, 0, 40))
}

func uz2(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 2))
	}
	zsu(buf[0], 0, 16, u(dv))
	return buf[0][:2]
}

func z2u(k z) uint64 {
	return u(zgu(k, 0, 16))
}

func uz3(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 3))
	}
	zsu(buf[0], 0, 24, u(dv))
	return buf[0][:3]
}

func z3u(k z) uint64 {
	return u(zgu(k, 0, 24))
}

func uz4(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 4))
	}
	zsu(buf[0], 0, 32, u(dv))
	return buf[0][:4]
}

func z4u(k z) uint64 {
	return u(zgu(k, 0, 32))
}

func uz5(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 5))
	}
	zsu(buf[0], 0, 40, u(dv))
	return buf[0][:5]
}

func z6u(k z) uint64 {
	return u(zgu(k, 0, 48))
}

func uz6(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 6))
	}
	zsu(buf[0], 0, 48, u(dv))
	return buf[0][:6]
}

func z7u(k z) uint64 {
	return u(zgu(k, 0, 56))
}

func uz7(dv uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, 7))
	}
	zsu(buf[0], 0, 56, u(dv))
	return buf[0][:7]
}

func znu(k z, n int) uint64 {
	return u(zgu(k, 0, u(n)*8))
}

func uzn(dv, n uint64, buf ...z) z {
	if len(buf) == 0 {
		buf = append(buf, make(z, n))
	}
	zsu(buf[0], 0, n*8, u(dv))
	return buf[0][:n]
}

// n bit int in uint to int;
func udn(v, n uint64) int64 {
	if v&(1<<(n-1)) != 0 {
		return -d((v << (64 - n + 1)) >> (64 - n + 1))
	} else {
		return d((v << (64 - n)) >> (64 - n))
	}
}

// n bit int in uint to uint;
func dun(v d, n uint64) uint64 {
	if v < 0 {
		return u((v<<(64-n+1))>>(64-n+1)) | 1<<(n-1)
	} else {
		return u((v << (64 - n + 1)) >> (64 - n + 1))
	}
}

// any to float64;
func a2f(a any) (v float64) {
	var s string
	switch a.(type) {
	case []byte:
		s = string(a.([]byte))
	case string:
		s = string(a.(string))
	default:
		E("type error", tn(a), a)
	}
	i := 0
	if s[i] == '-' || s[i] == '+' {
		i += 1
		if i < len(s) && !(s[i+1] >= '0' && s[i+1] <= '9') {
			return 0
		}
	}
	for ; i < len(s); i++ {
		if !(s[i] >= '0' && s[i] <= '9') {
			if s[i] == '.' {
				i += 1
				if i < len(s) && s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
					}
				} else {
					i -= 1
				}
			}
			if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
				i += 1
				if s[i] == '-' || s[i] == '+' {
					i += 1
				}
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
					}
				} else {
					i -= 1
					if s[i] == '-' || s[i] == '+' {
						i -= 1
					}
				}
			}
			break
		}
	}
	f64, f64e := strconv.ParseFloat(s[:i], 64)
	if f64e == nil {
		return f64
	}
	return 0
}

func abs[T Number](a T) T {
	if a < 0 {
		return -a
	}
	return a
}

// uint64 lefdt set value;
func uls(ob uint64, vbn int, lb u) uint64 {
	return ob&((1<<(64-vbn))-1) | lb<<(64-vbn)
}

// uint64 left get value;
func ulg(ob uint64, vbn int) uint64 {
	return ob >> (64 - vbn)
}

// uint64 get bits by bit pisitions
func ugv(ob uint64, pos ...int) (ret uint64) {
	n := len(pos)
	for _, p := range pos {
		ret |= 1 & (ob >> (64 - p)) << (n - 1)
		n -= 1
	}
	return ret
}

// uint64 right set value;
func urs(ob uint64, vbn int, v u) u {
	return ob&(((1<<(64-vbn))-1)<<vbn) | v
}

// uint64 right get value;
func urg(ob uint64, vbn int) u {
	return ob << (64 - vbn) >> (64 - vbn)
}

// uint64 middle set value;
func ums(ob u, st, vbn int, v u) u {
	return ob&^(((1<<vbn)-1)<<(64-st-vbn)) | v<<(64-st-vbn)
}

// uint64 middle get value;
func umg(ob u, st, vbn int) u {
	return ob & (((1 << vbn) - 1) << (64 - st - vbn))
}

// any integer middle get;
func itg[T Integer](ob T, st, vbn int) T {
	return ob & (((1 << vbn) - 1) << (64 - st - vbn))
}

type FileLineIter struct {
	f  *os.File
	bl *bufio.Reader
	li []byte
	er error
}

// file open with create append;
func NewFileLineIter(path string) (fli *FileLineIter) {
	of, ofe := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if ofe != nil {
		ppr(ofe)
	}
	bl := bufio.NewReader(of)
	return &FileLineIter{f: of, bl: bl}
}

func (fli *FileLineIter) Next() (bo bool) {
	fli.li, fli.er = fli.bl.ReadBytes('\n')
	if fli.er != nil {
		return false
	}
	return true
}

func (fli *FileLineIter) Line() (z, error) {
	return fli.li, fli.er
}

func (fli *FileLineIter) Close() error {
	return fli.f.Close()
}

// path funcs
// path env find name
func paefn(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]")
		for _, pa := range pals {
			if pae(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return errors.New("found")
		}
		return nil
	})
	return fullpath
}

// dir size
func disize(dir string) int64 {
	totalsize := d0
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		totalsize += info.Size()
		return nil
	})
	return totalsize
}

// dir parent dirs
func dips(dipath string) (pds []s) {
	es := []string{}
	ss := srs(dipath, "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	return es
}

// dir env filter file;
func dienvflfi(dipath, name string) (fullpath s) {
	es := []string{}
	ss := srs(dipath, "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]]")
		for _, pa := range pals {
			if fie(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	filepath.Walk(dipath, func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// dir env filter dir;
func dienvfldi(dipath, name string) (fullpath s) {
	es := []string{}
	ss := srs(dipath, "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]]")
		for _, pa := range pals {
			if die(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	dialldi(dipath, func(path string, islink bool, di fs.DirEntry) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// env filter file;
func envflfi(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]]")
		for _, pa := range pals {
			if fie(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// env filter dir;
func envfldi(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]]")
		for _, pa := range pals {
			if die(pa + "/" + name) {
				return distd(pa + "/" + name)
			}
		}
	}
	dialldi(dicur(), func(path string, islink bool, di fs.DirEntry) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

func pastat(path string) fs.FileInfo {
	st, ste := os.Stat(path)
	if ste == nil {
		return st
	}
	return nil
}

func pastd(path string) string {
	return paa(path)
}

// path dir
func padi(pa s) s {
	pa = paa(pa)
	pa = strr(pa, "/\\")
	pi := slia(pa, "/\\")
	if pi == -1 {
		return ""
	}
	return pa[:pi+1]
}

// path size
func pasi(pa s) int64 {
	st, ste := os.Stat(pa)
	if ste == nil {
		if st.IsDir() {
			totalsize := d0
			filepath.Walk(pa, func(path string, info fs.FileInfo, err error) error {
				totalsize += info.Size()
				return nil
			})
			return totalsize
		} else {
			return st.Size()
		}
	}
	return 0
}

// path to absolute full path;
func paa(path string) string {
	if path == "" {
		return ""
	}
	var bprefixslash bool
	if path[0] == '/' || path[0] == '\\' {
		bprefixslash = true
	}
	var bsepend bool
	if path[len(path)-1] == '/' || path[len(path)-1] == '\\' {
		bsepend = true
	}
	path = regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, "/")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	cdir := ""
	if runtime.GOOS == "windows" {
		if path[1] != ':' {
			cdir = dicur()
		}
	} else if path[0] != '/' {
		cdir = dicur()
	}
	cdirls := strings.Split(cdir, "/")
	if len(cdirls) > 0 {
		cdirls = cdirls[:len(cdirls)-1]
	}
	if path[0] == '/' || path[1] == ':' {
		if len(cdirls) > 0 {
			cdirls = cdirls[:1]
		}
	}
	pathls := strings.Split(path, "/")
	for i := 0; i < len(pathls); i++ {
		if pathls[i] == "." || pathls[i] == "" {
			if bprefixslash && len(cdirls) == 0 {
				cdirls = append(cdirls, "")
			}
		} else if pathls[i] == ".." {
			if len(pathls)-1 >= 0 {
				cdirls = cdirls[:len(cdirls)-1]
			}
		} else {
			cdirls = append(cdirls, pathls[i])
		}
	}
	okpath := strings.Join(cdirls, "/")
	if bsepend {
		okpath += "/"
	}
	if die(okpath) {
		if !strings.HasSuffix(okpath, "/") {
			okpath += "/"
		}
	}
	return okpath
}

// path to absolute path;path can be url;referpath 如是目录必须"/"结尾;"
func paabs(path, referpath string) string {
	if path == "" {
		return ""
	}
	if si(path, "://") != -1 {
		nsi := si(path, "#")
		if nsi != -1 {
			path = path[:nsi]
		}
		return path
	}
	if path[0] == '#' {
		return referpath
	}
	if path[0] == '/' || path[1] == ':' {
		return path
	}
	var bprefixslash bool
	if path[0] == '/' || path[0] == '\\' {
		bprefixslash = true
	}
	var bsepend bool
	if path[len(path)-1] == '/' || path[len(path)-1] == '\\' {
		bsepend = true
	}
	path = regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, "/")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	cdir := referpath
	cdirls := strings.Split(cdir, "/")
	if len(cdirls) > 0 {
		cdirls = cdirls[:len(cdirls)-1]
	}
	if path[0] == '/' || path[1] == ':' {
		if len(cdirls) > 0 {
			cdirls = cdirls[:1]
		}
	}
	pathls := strings.Split(path, "/")
	for i := 0; i < len(pathls); i++ {
		if pathls[i] == "." || pathls[i] == "" {
			if bprefixslash && len(cdirls) == 0 {
				cdirls = append(cdirls, "")
			}
		} else if pathls[i] == ".." {
			if len(pathls)-1 >= 0 {
				cdirls = cdirls[:len(cdirls)-1]
			}
		} else {
			cdirls = append(cdirls, pathls[i])
		}
	}
	if len(cdirls) >= 3 && len(cdirls[0]) > 0 && cdirls[0][len(cdirls[0])-1] == ':' && cdirls[1] == "" && cdirls[2] == "" {
		for i := 0; i < len(cdirls); i += 1 {
			cdirls[i] = slo(cdirls[i])
			if i == 0 {
				break
			}
		}
	}
	okpath := strings.Join(cdirls, "/")
	if bsepend {
		okpath += "/"
	}
	return okpath
}

var httphostre = regexp.MustCompile("(?i)https?://[^/]+/")

func UrlStd(url string) (outurl string) {
	if sprei(url, "http://") || sprei(url, "https://") {
		hsi := si(url[8:], "/")
		if hsi == -1 {
			url = slo(url) + "/"
		} else {
			url = slo(url[:8+hsi]) + url[8+hsi:]
		}
	}
	uqi := si(url, "?")
	if uqi != -1 {
		urlpre := srex(url[:uqi], "([^:])/+", "#1/", -1)
		namevals := ssp(url[uqi+1:], "&")
		var names []string
		var vals []string
		for _, nv := range namevals {
			nvsegs := ssp(nv, "=")
			if len(nvsegs) == 2 {
				names = append(names, nvsegs[0])
				vals = append(vals, nvsegs[1])
			}
		}
		Sort[string](names, scmp, func(i, j int) {
			vals[i], vals[j] = vals[j], vals[i]
		})
		rl := []byte{}
		for nai, na := range names {
			if nai > 0 {
				rl = append(rl, '&')
			}
			rl = append(rl, []byte(na)...)
			rl = append(rl, '=')
			rl = append(rl, []byte(vals[nai])...)
		}
		if len(rl) > 0 {
			return urlpre + "?" + s(rl)
		} else {
			return urlpre
		}
	} else {
		url = srex(url, "([^:])/+", "#1/", -1)
	}
	return url
}
func UrlParamStd(url string) (outurl string) {
	uqi := si(url, "?")
	if uqi != -1 {
		namevals := ssp(url[uqi+1:], "&")
		var names []string
		var vals []string
		for _, nv := range namevals {
			nvsegs := ssp(nv, "=")
			if len(nvsegs) == 2 {
				names = append(names, nvsegs[0])
				vals = append(vals, nvsegs[1])
			}
		}
		Sort[string](names, scmp, func(i, j int) {
			vals[i], vals[j] = vals[j], vals[i]
		})
		rl := []byte{}
		for nai, na := range names {
			if nai > 0 {
				rl = append(rl, '&')
			}
			rl = append(rl, []byte(na)...)
			rl = append(rl, '=')
			rl = append(rl, []byte(vals[nai])...)
		}
		if len(rl) > 0 {
			return url[:uqi+1] + s(rl)
		} else {
			return url[:uqi]
		}
	}
	return url
}

// url path to absolute path;path can be url;referpath 如是目录必须"/"结尾;"
func UrlAbs(path, referpath string) string {
	path = strs(path)
	nsi := si(path, "#")
	if nsi != -1 {
		path = path[:nsi]
	}
	if path == "" {
		return ""
	}
	if sprei(path, "http://") {
		return UrlStd(path)
	}
	if sprei(path, "https://") {
		return UrlStd(path)
	}
	if len(path) >= 2 && path[0] == '/' && path[1] == '/' {
		ed := si(referpath, "://")
		if ed != -1 {
			return UrlStd(referpath[:ed+1] + path)
		} else {
			fmt.P("warning url refer path format error", referpath)
			return ""
		}
	}
	if path[0] == '/' {
		if si(path, "/../") == -1 && si(path, "/./") == -1 {
			ed := si(referpath[8:], "/")
			if ed != -1 {
				return UrlStd(referpath[:8+ed] + path)
			} else {
				fmt.P("warning url refer path format error", referpath)
				return ""
			}
		}
	}
	if len(path) >= 3 && path[0] == ':' && path[1] == '/' && path[2] == '/' {
		ed := si(referpath, "://")
		if ed != -1 {
			return UrlStd(referpath[:ed] + path)
		} else {
			fmt.P("warning url refer path format error", referpath)
			return ""
		}
	}
	var bprefixslash bool
	if path[0] == '/' {
		bprefixslash = true
		path = path[1:]
	}
	qi3 := si(path, "?")
	var pathsegs []string
	if qi3 != -1 {
		pathsegs = regexp.MustCompile("/+").Split(path[:qi3], -1)
	} else {
		pathsegs = regexp.MustCompile("/+").Split(path, -1)
	}
	marl := regexp.MustCompile("(https?://[^/]+/)(.*)").FindAllStringSubmatch(referpath, -1)
	if len(marl) > 0 {
		qi := si(marl[0][2], "?")
		urlpath := marl[0][2]
		if qi != -1 {
			urlpath = marl[0][2][:qi]
		}
		rfsegs := regexp.MustCompile("/+").Split(urlpath, -1)
		newsegs := []string{}
		if bprefixslash == false {
			if referpath[len(referpath)-1] == '/' {
				for _, seg := range rfsegs {
					newsegs = append(newsegs, seg)
				}
			} else {
				for segi, seg := range rfsegs {
					if segi != len(rfsegs)-1 {
						newsegs = append(newsegs, seg)
					}
				}
			}
		}
		for _, seg := range pathsegs {
			switch seg {
			case ".":
			case "..":
				if len(newsegs)-1 >= 0 {
					newsegs = newsegs[:len(newsegs)-1]
				}
			default:
				newsegs = append(newsegs, seg)
			}
		}
		if len(newsegs) > 0 {
			newsegs[len(newsegs)-1] = UrlParamStd(newsegs[len(newsegs)-1])
		}
		if qi3 != -1 {
			return slo(marl[0][1]) + sjoin(newsegs, "/") + UrlParamStd(path[qi3:])
		} else {
			return slo(marl[0][1]) + sjoin(newsegs, "/")
		}
	}
	return ""
}

// path relate to current dir;
func parelcur(pa string) string {
	pa = pastd(pa)
	cdir := dicur()
	p1s := regexp.MustCompile("[/\\\\]").Split(pa, -1)
	p2s := regexp.MustCompile("[/\\\\]").Split(cdir, -1)
	i := 0
	for i = 0; i < len(p1s); i++ {
		if i < len(p2s) && p1s[i] == p2s[i] {
			continue
		} else {
			break
		}
	}
	pathnew := ""
	for j := 0; j < len(p1s)-(i+1); j++ {
		pathnew += ".." + "/"
	}
	pathnew += strings.Join(p2s[i:], "/")
	return pathnew
}

// path relate to relpath;
func parel(path, relpath string) string {
	pa := pastd(path)
	cdir := relpath
	p1s := strings.SplitAny(pa, "/\\")
	p2s := strings.SplitAny(cdir, "/\\")
	i := 0
	for i = 0; i < len(p1s); i++ {
		if i < len(p2s) && p1s[i] == p2s[i] {
			continue
		} else {
			break
		}
	}
	pathnew := ""
	for j := 0; j < len(p1s)-(i+1); j++ {
		pathnew += "../"
	}
	pathnew += strings.Join(p2s[i:], "/")
	return pathnew
}

// path exist;
func pae(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	} else {
		return false
	}
}

// strings funcs
// strings compare
func sscmp(s1, s2 []s) int {
	monI := min(len(s1), len(s2))
	for i := 0; i < monI; i += 1 {
		if cv := scmp(s1[i], s2[i]); cv != 0 {
			return cv
		}
	}
	if len(s1) > len(s2) {
		return 1
	} else if len(s1) < len(s2) {
		return -1
	} else {
		return 0
	}
}

func srr(v, regex, with string) string {
	return regexp.MustCompile(regex).ReplaceAllString(v, with)
}

func zrr(v []byte, regex string, with []byte) []byte {
	return regexp.MustCompile(regex).ReplaceAll(v, with)
}

// strings remove empty
func srms(ss []s) (so []s) {
	for i := len(ss) - 1; i >= 0; i -= 1 {
		if ss[i] == "" {
			ss = append(ss[:i], ss[i+1:]...)
		}
	}
	return ss
}

// strings remove value
func srmv(ss []s, val s) (so []s) {
	for i := len(ss) - 1; i >= 0; i -= 1 {
		if ss[i] == val {
			ss = append(ss[:i], ss[i+1:]...)
		}
	}
	return ss
}

// strings remove by regex=rx
func s1drmrx(ss []s, re *regexp.Regexp) (so []s) {
	for i := len(ss) - 1; i >= 0; i -= 1 {
		if re.MatchString(ss[i]) {
			ss = append(ss[:i], ss[i+1:]...)
		}
	}
	return ss
}

// []string funcs
func s1scp(v []string) (o []string) {
	for _, sv := range v {
		o = append(o, sv)
	}
	return o
}
func sp1scp(v *[]string) (o []string) {
	for _, sv := range *v {
		o = append(o, sv)
	}
	return o
}

// string funcs
// string is integer
func siI(v s) (b bool) {
	return numre.MatchString(v)
}

// string is float
func sisf(v s) (b bool) {
	if len(v) == 0 {
		return false
	}
	var dotcnt, ecnt uint8
	i := 0
	if v[0] == '-' {
		i += 1
	}
	if uuisd(v[i]) {
		i += 1
		for ; i < len(v); i += 1 {
			if uuisd(v[i]) {
				//do nothin
			} else if v[i] == '.' && dotcnt == 0 && ecnt == 0 && i+1 < len(v) && uuisd(v[i+1]) {
				dotcnt += 1
				i += 1
			} else if (v[i] == 'e' || v[i] == 'E') && ecnt == 0 {
				if i+1 < len(v) && uuisd(v[i+1]) {
					ecnt += 1
					i += 1
				} else if i+2 < len(v) && v[i+1] == '-' && uuisd(v[i+2]) {
					ecnt += 1
					i += 2
				} else {
					return false
				}
			} else {
				return false
			}
		}
		return true
	}
	return false
}

func sisU(v string) bool {
	if len(v) == 0 {
		return false
	}
	for _, c := range v {
		if !ruisd(c) {
			return false
		}
	}
	return true
}

func sisI(v string) bool {
	if len(v) == 0 {
		return false
	}
	i := 0
	if v[0] == '-' {
		i += 1
	}
	if i < len(v) {
		for ; i < len(v); i += 1 {
			if !uuisd(v[i]) {
				return false
			}
		}
		return true
	} else {
		return false
	}
}

func sitm(v s) (b bool) {
	if tmre.MatchString(v) {
		return true
	}
	return b
}

// string split by seporater;
func ssp(s0 any, sep s) []s {
	switch s0.(type) {
	case z:
		return strings.Split(s(s0.(z)), s(sep))
	case s:
		return strings.Split(s(s0.(s)), s(sep))
	default:
		E("type errror", tn(s0))
	}
	return nil
}

// string split by seporater n;
func sspn(s0 s, sep s, n int) []s {
	return strings.SplitN(s0, s(sep), n)
}

// bytes split by seporater;
func zsp(s0 z, sep any) []z {
	switch sep.(type) {
	case s:
		return bytes.Split(s0, z(sep.(s)))
	case z:
		return bytes.Split(s0, z(sep.(z)))
	default:
		return bytes.Split(s0, az(sep))
	}
}

// string first split string;
func sfs(s0, sep s) s {
	i := si(s0, sep)
	if i == -1 {
		i = len(s0)
	}
	return s0[:i]
}

// string split string 0;
func ss0(s0, sep s) s {
	i := si(s0, sep)
	if i == -1 {
		i = len(s0)
	}
	return s0[:i]
}

// bytes first split bytes;
func zfs(s0, sep z) z {
	i := zi(s0, sep)
	return s0[:i]
}

func ddz(v dd) z {
	return []byte{byte(v)}
}

func uuz(v uu) z {
	return []byte{byte(v)}
}

// string concate bytes;
func sco(as ...any) (o s) {
	return scos("", as...)
}

func scos(sep s, as ...any) (o s) {
	ob := []byte{}
	for ai, a := range as {
		switch a.(type) {
		case s:
			ob = append(ob, z(a.(s))...)
		case []byte:
			ob = append(ob, z(a.(z))...)
		case I:
			ob = append(ob, z(Iz(a.(I)))...)
		case U:
			ob = append(ob, z(Uz(a.(U)))...)
		case d:
			ob = append(ob, z(dz(a.(d)))...)
		case u:
			ob = append(ob, z(uz(a.(u)))...)
		case d4:
			ob = append(ob, z(d4z(a.(d4)))...)
		case u4:
			ob = append(ob, z(u4z(a.(u4)))...)
		case d2:
			ob = append(ob, z(d2z(a.(d2)))...)
		case u2:
			ob = append(ob, z(u2z(a.(u2)))...)
		case dd:
			ob = append(ob, z(ddz(a.(dd)))...)
		case uu:
			ob = append(ob, z(uuz(a.(uu)))...)
		case f:
			ob = append(ob, z(fz(a.(f)))...)
		case f4:
			ob = append(ob, z(f4z(a.(f4)))...)
		case []s:
			for _, v := range a.([]s) {
				ob = append(ob, z(v)...)
			}
		case [][]byte:
			for _, v := range a.([]z) {
				ob = append(ob, z(v)...)
			}
		case []I:
			for _, v := range a.([]I) {
				ob = append(ob, z(Iz(v))...)
			}
		case []U:
			for _, v := range a.([]U) {
				ob = append(ob, z(Uz(v))...)
			}
		case []d:
			for _, v := range a.([]d) {
				ob = append(ob, z(dz(v))...)
			}
		case []u:
			for _, v := range a.([]u) {
				ob = append(ob, z(uz(v))...)
			}
		case []d4:
			for _, v := range a.([]d4) {
				ob = append(ob, z(d4z(v))...)
			}
		case []u4:
			for _, v := range a.([]u4) {
				ob = append(ob, z(u4z(v))...)
			}
		case []d2:
			for _, v := range a.([]d2) {
				ob = append(ob, z(d2z(v))...)
			}
		case []u2:
			for _, v := range a.([]u2) {
				ob = append(ob, z(u2z(v))...)
			}
		case []dd:
			for _, v := range a.([]dd) {
				ob = append(ob, z(ddz(v))...)
			}
		// case []uu:
		// 	ob = append(ob, z(uuz(a.(uu)))...)
		case []f:
			for _, v := range a.([]f) {
				ob = append(ob, z(fz(v))...)
			}
		case []f4:
			for _, v := range a.([]f4) {
				ob = append(ob, z(f4z(v))...)
			}
		default:
			E("type error", tn(a), a)
		}
		if ai != len(as)-1 {
			ob = append(ob, z(sep)...)
		}
	}
	return s(ob)
}

// string replace all string;
func sr(s0 any, sf, sr s) s {
	switch v := s0.(type) {
	case s:
		return strings.Replace(v, sf, sr, -1)
	case z:
		return strings.Replace(s(v), sf, sr, -1)
	default:
		return strings.Replace(fm("%v", s0), sf, sr, -1)
	}
}

// string replace all string n times;
func srn(s0 any, sf, sr s, n int) s {
	switch v := s0.(type) {
	case s:
		return strings.Replace(v, sf, sr, n)
	case z:
		return strings.Replace(s(v), sf, sr, n)
	default:
		return strings.Replace(fm("%v", s0), sf, sr, n)
	}
}

// // string regex replace all match string;
// func srs(s0, frx, sr s) s {
// 	return regexp.MustCompile(frx).ReplaceAllString(s0, sr)
// }

// string regex find=fd a string;
func sfdrx(s0, frx s) s {
	return regexp.MustCompile(frx).FindString(s0)
}

// string regex find all strings;
func sfdrxa(s0, frx s) []s {
	return regexp.MustCompile(frx).FindAllString(s0, -1)
}

// string replace=rp regex string;
func srxrpa(s0, frx, with s) string {
	return regexp.MustCompile(frx).ReplaceAllString(s0, with)
}

// trim
func tri(s0, v s) s {
	return strings.Trim(s0, v)
}

// trim right
func trr(s0, v s) s {
	return strings.TrimRight(s0, v)
}

// trim left;
func trl(s0, v s) s {
	return strings.TrimLeft(s0, v)
}

// trim space;
func trs(s0 s) s {
	return strings.Trim(s0, " \r\n\t")
}

// string index -1 return 0;
func si0(s0, sf s) I {
	pos := strings.Index(s0, sf)
	if pos == -1 {
		return 0
	}
	return pos
}

// string index -1 return max;
func sim(s0, sf s) I {
	pos := strings.Index(s0, sf)
	if pos == -1 {
		return len(s0)
	}
	return pos
}

// string prefix with;
func sprei(s0, sf s) bool {
	samecnt := 0
	for i := 0; i < len(sf); i += 1 {
		if i < len(s0) {
			if btlo(s0[i]) == btlo(sf[i]) {
				samecnt += 1
			} else {
				break
			}
		} else {
			break
		}
	}
	return samecnt == len(sf)
}

// string prefix with;
func ssufi(s0, sf s) bool {
	samecnt := 0
	st := len(s0) - len(sf)
	for i := len(sf) - 1; i >= 0; i -= 1 {
		if st+i < len(s0) {
			if btlo(s0[st+i]) == btlo(sf[i]) {
				samecnt += 1
			} else {
				break
			}
		} else {
			break
		}
	}
	return samecnt == len(sf)
}

// string has prefix
func spre(va, pre string) bool {
	return strings.HasPrefix(va, pre)
}

// string has suffix
func ssuf(va, pre string) bool {
	return strings.HasSuffix(va, pre)
}

// string prefix with;
func spres(s0 s, sfs []s) string {
	for _, sf := range sfs {
		if strings.HasPrefix(s0, sf) {
			return sf
		}
	}
	return ""
}

// string suffix with;
func ssufs(s0 s, sfs []s) string {
	for _, sf := range sfs {
		if strings.HasSuffix(s0, sf) {
			return sf
		}
	}
	return ""
}

// string prefix with;
func zpref(s0 z, sf any) bool {
	switch v := sf.(type) {
	case []byte:
		return bytes.HasPrefix(s0, v)
	case string:
		return bytes.HasPrefix(s0, z(v))
	default:
		E("type error", tn(v), v)
	}
	return false
}

// string suffix with;
func zsufa(s0 z, sf any) bool {
	switch v := sf.(type) {
	case []byte:
		return bytes.HasSuffix(s0, v)
	case string:
		return bytes.HasSuffix(s0, z(v))
	default:
		E("type error", tn(v), v)
	}
	return false
}

// string suffix with;
func zsufss(s0 z, sfs []s) string {
	for _, sf := range sfs {
		if bytes.HasSuffix(s0, z(sf)) {
			return sf
		}
	}
	return ""
}

// string to low;
func slo(s0 s) s {
	return strings.ToLower(s0)
}

// string to upper;
func sup(s0 s) s {
	return strings.ToUpper(s0)
}

// bytes last index any;
func zla(s0 z, sf any) I {
	switch f := sf.(type) {
	case []byte:
		return bytes.LastIndexAny(s0, s(f))
	case string:
		return bytes.LastIndexAny(s0, s(f))
	default:
		E("bytes find value type error", tn(f), f)
	}
	return -1
}

// bytes find replace;
func zr(s0, sf, sr z) z {
	return bytes.Replace(s0, sf, sr, -1)
}

func bnI(b bool) int {
	if b {
		return 1
	}
	return 0
}

func Ibn(i int) (b bool) {
	if i == 0 {
		return false
	}
	return true
}

// bytes is all zero
func ziszero(v z) bool {
	for _, a := range v {
		if a != 0 {
			return false
		}
	}
	return true
}

func zbo(v z) bool {
	switch len(v) {
	case 1:
		if v[0] != 0 {
			return true
		}
		return false
	case 2:
		if binary.BigEndian.Uint16(v) != 0 {
			return true
		}
		return false
	case 4:
		if binary.BigEndian.Uint32(v) != 0 {
			return true
		}
		return false
	case 8:
		if binary.BigEndian.Uint64(v) != 0 {
			return true
		}
		return false
	default:
		E("unsupport bytes to bool", v)
	}
	return false
}

// bool funcs
// boolean any to string;
func Bas(b any) string {
	switch b.(type) {
	case bool:
		if b.(bool) {
			return "true"
		} else {
			return "false"
		}
	case int:
		if b.(int) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int8:
		if b.(int8) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int16:
		if b.(int16) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int32:
		if b.(int32) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int64:
		if b.(int64) != 0 {
			return "true"
		} else {
			return "false"
		}

	case uint:
		if b.(uint) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint8:
		if b.(uint8) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint16:
		if b.(uint16) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint32:
		if b.(uint32) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint64:
		if b.(uint64) != 0 {
			return "true"
		} else {
			return "false"
		}
	case string:
		if b.(string) == "false" || b.(string) == "0" || b.(string) == "" {
			return "false"
		} else {
			return "true"
		}
	case []byte:
		if s(b.(z)) == "false" || s(b.(z)) == "0" || s(b.(z)) == "" {
			return "false"
		} else {
			return "true"
		}
	default:
		E("type error", tn(b), b)
	}
	return "false"
}

// string to bool;
func sB(s0 s) bool {
	if s0 == "false" || s0 == "0" || s0 == "" {
		return false
	} else {
		return true
	}
}

// string to bool
func sbo(v s) bool {
	if v == "true" {
		return true
	} else {
		return false
	}
}

// string to bool
func szbo(v z) bool {
	if s(v) == "true" {
		return true
	} else {
		return false
	}
}

// bool to string bool
func bos(b bool) s {
	if b {
		return "true"
	} else {
		return "false"
	}
}

// encode flate compress;level [-2, 9];
func enflate(src []byte, level int, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset()
	zw, err := flate.NewWriter(b, level)
	if err != nil {
		E("enflate error", err)
	}
	zw.Write(src)
	zw.Close()
	return b.Bytes()
}

// decode flate compress;
func deflate(src, outbuf []byte) []byte {
	if len(src) == 0 {
		return []byte{}
	}
	b := bytes.NewBuffer(src)
	zr := flate.NewReader(nil)
	if err := zr.(flate.Resetter).Reset(b, nil); err != nil {
		E("deflate error", err, "source flate length", len(src))
	}
	b2 := bytes.NewBuffer(outbuf)
	b2.Reset()
	outw := bufio.NewWriter(b2)
	if _, err := io.Copy(outw, zr); err != nil {
		E("deflate rror", err, "source flate length", len(src))
	}
	if err := zr.Close(); err != nil {
		E("deflate error", err, "source flate length", len(src))
	}
	return b2.Bytes()
}

// gzip compress;
func engz(data []byte, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset() //初始化后应该reset
	gzw := gzip.NewWriter(nil)
	defer gzw.Close()
	gzw.Write(data)
	gzw.Flush()
	return b.Bytes()
}

// gzip uncompress
func degz(data []byte, outbuf []byte) []byte {
	b := bytes.NewBuffer(nil)
	binary.Write(b, binary.LittleEndian, data)
	r, err := gzip.NewReader(b)
	if err != nil {
		return nil
	} else {
		//no size no use outbuf;
		defer r.Close()
		undatas, err := ioutil.ReadAll(r)
		if err != nil {
			return nil
		}
		return undatas
	}
}

func ensnappy(data, outbuf []byte) []byte {
	return snappy.Encode(outbuf, data)
}

// 解压byte
func desnappy(data, outbuf []byte) []byte {
	un, _ := snappy.Decode(outbuf, data)
	return un
}

func enlz4(src, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset()
	zw := lz4.NewWriter(b)
	zw.Write(src)
	zw.Close()
	return b.Bytes()
}

func delz4(src, outbuf []byte) []byte {
	wr := bytes.NewBuffer(outbuf)
	wr.Reset()
	var b *bytes.Reader
	b = bytes.NewReader(src)
	zr := lz4.NewReader(b)
	uncompressedSize, err := io.Copy(wr, zr)
	if err != nil {
		log.Println("Lz4Decode src", src)
		E(":Lz4Lz4Decode error")
	}
	unbs := wr.Bytes()
	if len(unbs) != int(uncompressedSize) {
		E(":error")
	}
	return unbs
}

func enxz(src, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset()
	w, err := xz.NewWriter(b)
	if err != nil {
		log.Fatalf("xz.NewWriter error %s", err)
	}
	if _, err := io.WriteString(w, string(src)); err != nil {
		log.Fatalf("WriteString error %s", err)
	}
	if err := w.Close(); err != nil {
		log.Fatalf("w.Close error %s", err)
	}
	return b.Bytes()
}

func dexz(src, outbuf []byte) []byte {
	if len(src) == 0 {
		return []byte{}
	}
	wr := bytes.NewBuffer(outbuf)
	wr.Reset()
	b := bytes.NewBuffer(src)
	xzr, xzre := xz.NewReader(b)
	if xzre != nil {
		log.Fatalf("NewReader error %s", xzre)
	}
	uncompressedSize, err := io.Copy(wr, xzr)
	if err != nil {
		log.Fatalf("io.Copy error %s", err)
	}
	unbs := wr.Bytes()
	if len(unbs) != int(uncompressedSize) {
		E(":error")
	}
	return unbs
}

func srnd(min int, maxs ...int) (outs string) {
	var max int = min
	if len(maxs) > 0 {
		max = maxs[0]
	}
	sublen := min + rand.Intn(max-min+1)
	outbs := make([]byte, 0, sublen)
	for i := 0; i < sublen; i++ {
		outbs = append(outbs, byte(32+rand.Intn(127-32)))
	}
	return string(outbs)
}

func zrnd(min int, maxs ...int) (out []byte) {
	var max int = min
	if len(maxs) > 0 {
		max = maxs[0]
	}
	size := min + rand.Intn(max-min+1)
	out = make([]byte, 0, size)
	for i := 0; i < size; i++ {
		out = append(out, byte(rand.Intn(256)))
	}
	return out
}

func zrndbuf(min int, max int, buf []byte) (outbt []byte) {
	zb := bytes.NewBuffer(buf)
	zb.Reset()
	size := min + rand.Intn(max-min+1)
	for i := 0; i < size; i++ {
		zb.WriteByte(byte(rand.Intn(256)))
	}
	return zb.Bytes()
}

// [0,1)
func frnd() f {
	return rand.Float64()
}

// [0,1)
func f4rnd() f4 {
	return rand.Float32()
}

// full int rand;
func Irnd() I {
	return rand.Intn(2)<<31 | rand.Int()
}

// full int64 rand;
func drnd() (out d) {
	return rand.Int63n(2)<<63 | rand.Int63()
}

// full int rand;
func Irndn(n I) I {
	return rand.Intn(n)
}

// full int64 rand;
func drndn(n int64) (out d) {
	return rand.Int63n(n)
}

// int  rand by range;
func Irndr(min, max int) (out I) {
	return min + rand.Intn(max-min)
}

// int64 rand by range;
func drndr(min, max int64) (out d) {
	return min + rand.Int63n(max-min)
}

func urnd() (out u) {
	return rand.Uint64()
}

func u4rnd() (out u4) {
	return rand.Uint32()
}

func Imax(vs ...I) I {
	ma := math.MinInt
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func Umax(vs ...U) U {
	ma := U0
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func dmax(vs ...d) d {
	ma := dma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func umax(vs ...u) u {
	ma := uma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func d4max(vs ...d4) d4 {
	ma := d4ma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func u4max(vs ...u4) u4 {
	ma := u4ma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func d2max(vs ...d2) d2 {
	ma := d2ma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func u2max(vs ...u2) u2 {
	ma := u2ma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func ddmax(vs ...dd) dd {
	ma := ddma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func uumax(vs ...uu) uu {
	ma := uuma
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

// bytes to hex;
func zh(bs []byte) string {
	return hex.EncodeToString(bs)
}

func tcmp[A Sortable](a, b A) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}

func Icmp(a, b int) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}

func dDivCeilmp(a, b int8) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func dcmp(a, b int64) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func d4cmp(a, b int32) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func d2cmp(a, b int16) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func ddcmp(a, b int8) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func Ucmp(a, b uint) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func uucmp(a, b uint8) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func u2cmp(a, b uint16) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func u4cmp(a, b uint32) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func ucmp(a, b uint64) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}

// any number to float64 bytes
func afz(v any, buf ...z) (fz []byte) {
	if len(buf) > 0 {
		fz = buf[0]
	} else {
		fz = make([]byte, 8)
	}
	switch vv := v.(type) {
	case uint8:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint8))))
	case uint16:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint16))))
	case uint32:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint32))))
	case uint64:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint64))))
	case int8:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int8))))
	case int16:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int16))))
	case int32:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int32))))
	case int64:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int64))))
	case int:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int))))
	case uint:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint))))
	case float32:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(float32))))
	case float64:
		binary.BigEndian.PutUint64(fz, math.Float64bits(v.(float64)))
	case bool:
		if vv {
			binary.BigEndian.PutUint64(fz, math.Float64bits(float64(1)))
		} else {
			binary.BigEndian.PutUint64(fz, math.Float64bits(float64(0)))
		}
	case []byte:
		ff := sf(string(v.([]byte)))
		binary.BigEndian.PutUint64(fz, math.Float64bits(ff))
	case string:
		ff := sf(v.(string))
		binary.BigEndian.PutUint64(fz, math.Float64bits(ff))
	default:
		E("type error", reflect.TypeOf(v).String(), v)
	}
	return fz
}

// any number to float32 bytes
func af4z(v any, buf ...z) (fz []byte) {
	if len(buf) > 0 {
		fz = buf[0]
	} else {
		fz = make([]byte, 4)
	}
	switch vv := v.(type) {
	case uint:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint))))
	case uint8:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint8))))
	case uint16:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint16))))
	case uint32:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint32))))
	case uint64:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint64))))
	case int:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int))))
	case int8:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int8))))
	case int16:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int16))))
	case int32:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int32))))
	case int64:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int64))))
	case float32:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(float32))))
	case float64:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(float64))))
	case bool:
		if vv {
			binary.BigEndian.PutUint32(fz, math.Float32bits(float32(1)))
		} else {
			binary.BigEndian.PutUint32(fz, math.Float32bits(float32(0)))
		}
	case []byte:
		ff := sf4(string(v.([]byte)))
		binary.BigEndian.PutUint32(fz, math.Float32bits(ff))
	case string:
		ff := sf4(v.(string))
		binary.BigEndian.PutUint32(fz, math.Float32bits(ff))
	default:
		E("type error", reflect.TypeOf(v).String(), v)
	}
	return fz
}

// string float to float64 bytes
func sfz(s0 s, buf ...z) (z0 z) {
	if len(buf) == 0 {
		buf = append(buf, make(z, 8))
	}
	ff := sf(s0)
	binary.BigEndian.PutUint64(buf[0], math.Float64bits(ff))
	return buf[0]
}

// string float to float64 bytes
func sf4z(s0 s, buf ...z) (z0 z) {
	if len(buf) == 0 {
		buf = append(buf, make(z, 4))
	}
	ff := f4(sf(s0))
	binary.BigEndian.PutUint32(buf[0], math.Float32bits(ff))
	return buf[0]
}

// any number to float64 string
func afs(v any) (fs s) {
	switch vv := v.(type) {
	case uint8:
		return fmt.Sprintf("%d", v.(uint8))
	case uint16:
		return fmt.Sprintf("%d", v.(uint16))
	case uint32:
		return fmt.Sprintf("%d", v.(uint32))
	case uint64:
		return fmt.Sprintf("%d", v.(uint64))
	case int8:
		return fmt.Sprintf("%d", v.(int8))
	case int16:
		return fmt.Sprintf("%d", v.(int16))
	case int32:
		return fmt.Sprintf("%d", v.(int8))
	case int64:
		return fmt.Sprintf("%d", v.(int64))
	case int:
		return fmt.Sprintf("%d", v.(int))
	case uint:
		return fmt.Sprintf("%d", v.(uint))
	case float32:
		return fmt.Sprintf("%g", v.(float32))
	case float64:
		return fmt.Sprintf("%g", v.(float64))
	case bool:
		if vv {
			return "1"
		}
		return "0"
	case []byte:
		return string(v.([]byte))
	case string:
		return v.(string)
	default:
		E("type error", reflect.TypeOf(v).String(), v)
	}
	return "0"
}

// any number to float32 string
func af4s(v any) (fs s) {
	switch vv := v.(type) {
	case uint8:
		return fmt.Sprintf("%d", v.(uint8))
	case uint16:
		return fmt.Sprintf("%d", v.(uint16))
	case uint32:
		return fmt.Sprintf("%d", v.(uint32))
	case uint64:
		return fmt.Sprintf("%d", v.(uint64))
	case int8:
		return fmt.Sprintf("%d", v.(int8))
	case int16:
		return fmt.Sprintf("%d", v.(int16))
	case int32:
		return fmt.Sprintf("%d", v.(int8))
	case int64:
		return fmt.Sprintf("%d", v.(int64))
	case int:
		return fmt.Sprintf("%d", v.(int))
	case uint:
		return fmt.Sprintf("%d", v.(uint))
	case float32:
		return fmt.Sprintf("%g", v.(float32))
	case float64:
		return fmt.Sprintf("%g", float32(v.(float64)))
	case bool:
		if vv {
			return "1"
		}
		return "0"
	case []byte:
		val := zf4(vv)
		return fmt.Sprintf("%g", val)
	case string:
		val := sf4(vv)
		return fmt.Sprintf("%g", val)
	default:
		E("type error", reflect.TypeOf(v).String(), v)
	}
	return "0"
}

// quick sort multiple slices
func qsm[T Sortable](cmpf func(T, T) int, temp_get func(i int), item_set func(set_lefti, set_righti int), temp_restore func(i int), key []T, left, right int) {
	if right-left < 1 {
		return
	}
	p := (left + right) / 2
	temp := key[p]
	temp_get(p)
	i, j := left, right
	for i <= j {
		for j >= p && key[j] >= temp {
			j--
		}
		if j > p {
			key[p] = key[j]
			item_set(p, j)
			p = j
		}
		for i <= p && key[i] <= temp {
			i++
		}
		if i < p {
			key[p] = key[i]
			item_set(p, i)
			p = i
		}
	}
	key[p] = temp
	temp_restore(p)
	if p-left > 1 {
		qsm[T](cmpf, temp_get, item_set, temp_restore, key, left, p-1)
	}
	if right-p > 1 {
		qsm[T](cmpf, temp_get, item_set, temp_restore, key, p+1, right)
	}
}

// sort any slice;变为非递归应该更快
func qs[T any](cmpf func(a, b T) int, v []T) (o []T) {
	if len(v) < 1 {
		return o
	}
	left := 0
	right := len(v) - 1
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && cmpf(v[j], temp) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && cmpf(v[i], temp) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		qs[T](cmpf, v[left:p])
	}
	if right-p > 1 {
		qs[T](cmpf, v[p+1:right+1])
	}
	return v
}

// sort no recursive;
func quicksortnr[T any](cmpf func(a, b T) int, v0 []T) (o []T) {
	var vv [][]T
	vv = append(vv, v0)
	vvi := 0
	for vvi < len(vv) {
		v := vv[vvi]
		left := 0
		right := len(v) - 1
		if right <= left {
			vvi += 1
			continue
		}
		p := (left + right) / 2
		temp := v[p]
		i, j := left, right
		for i < j {
			for j > p && cmpf(v[j], temp) >= 0 {
				j--
			}
			if j > p {
				v[p] = v[j]
				p = j
			}
			for i < p && cmpf(v[i], temp) <= 0 {
				i++
			}
			if i < p {
				v[p] = v[i]
				p = i
			}
		}
		v[p] = temp
		vvi += 1
		if p-left > 1 {
			vv = append(vv, v[left:p])
		}
		if right-p > 1 {
			vv = append(vv, v[p+1:right+1])
		}
	}
	return v0
}

/*
// from ai quick sort multiple slices
func qsm[T Sortable](cmpf func(T, T) int, arr []T, left, right int, item_exchange func(set_lefti, set_righti int)) {
	if left >= right {
		return
	}
	// 分区，返回基准下标
	pivot := arr[right] // 选最右侧为基准
	i := left - 1       // 小于区边界
	for j := left; j < right; j++ {
		if cmpf(arr[j], pivot) <= 0 {
			i++
			arr[i], arr[j] = arr[j], arr[i]
			item_exchange(i, j)
		}
	}
	// 基准归位
	arr[i+1], arr[right] = arr[right], arr[i+1]
	qsm[T](cmpf, arr, left, i, item_exchange)
	qsm[T](cmpf, arr, i+2, right, item_exchange)
}

// from ai quick sort multiple slices
func qs[T any](cmpf func(T, T) int, arr []T, left, right int) {
	if left >= right {
		return
	}
	// 分区，返回基准下标
	pivot := arr[right] // 选最右侧为基准
	i := left - 1       // 小于区边界
	for j := left; j < right; j++ {
		if cmpf(arr[j], pivot) <= 0 {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	// 基准归位
	arr[i+1], arr[right] = arr[right], arr[i+1]
	qs[T](cmpf, arr, left, i)
	qs[T](cmpf, arr, i+2, right)
}
*/

// quick find asc sorted slice great than value;
func quickfdgt[T any](cmpf func(a, b T) int, v0 []T, in T) (out T, b bool) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	for {
		if cmpf(v0[monI], in) > 0 {
			b = true
			out = v0[monI]
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				if cmpf(v0[st], in) > 0 {
					b = true
					out = v0[st]
				}
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else {
			break
		}
	}
	return out, b
}

// quick find asc sorted slice less than value;
func quickfdle[T any](cmpf func(a, b T) int, v0 []T, in T) (out T, b bool) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	for {
		if cmpf(v0[monI], in) > 0 {
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			b = true
			out = v0[monI]
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				if cmpf(v0[ed], in) < 0 {
					b = true
					out = v0[ed]
				}
				break
			}
		} else {
			break
		}
	}
	return out, b
}

// quick find asc sorted slice great than or equal value;
func quickfdgteq[T any](cmpf func(a, b T) int, v0 []T, in T) (out T, b bool) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	for {
		if cmpf(v0[monI], in) > 0 {
			b = true
			out = v0[monI]
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				if cmpf(v0[st], in) > 0 {
					b = true
					out = v0[st]
				}
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else {
			b = true
			out = v0[monI]
			break
		}
	}
	return out, b
}

// quick find asc sorted slice less than or equal value;
func quickfdlteq[T any](cmpf func(a, b T) int, v0 []T, in T) (out T, b bool) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	for {
		if cmpf(v0[monI], in) > 0 {
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			b = true
			out = v0[monI]
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				if cmpf(v0[ed], in) < 0 {
					b = true
					out = v0[ed]
				}
				break
			}
		} else {
			b = true
			out = v0[monI]
			break
		}
	}
	return out, b
}

// quick find asc sorted slice equal value index;
func quickindex[T any](cmpf func(a, b T) int, v0 []T, in T) (index int) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	index = -1
	for {
		if cmpf(v0[monI], in) > 0 {
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else {
			index = monI
			break
		}
	}
	return index
}

// string or bytes md5 16 bytes
func amd5(data any, buf ...byte) (out z) {
	m5 := md5.New()
	switch a := data.(type) {
	case string:
		m5.Write(z(a))
	case []byte:
		m5.Write(a)
	}
	return m5.Sum(buf)
}

// 32 hex chars
func amd5h(data any) (out s) {
	return zh(amd5(data))
}

// string or bytes sha1 20 bytes
func asha1(data any, buf ...byte) (bs []byte) {
	ha := sha1.New()
	switch a := data.(type) {
	case string:
		ha.Write(z(a))
	case []byte:
		ha.Write(a)
	}
	return ha.Sum(buf)
}

// 40 hex chars
func asha1h(data any) (hex s) {
	return zh(asha1(data))
}

// string or bytes sha256 32 bytes
func asha256(data any, buf ...byte) (bs []byte) {
	ha := sha256.New()
	switch a := data.(type) {
	case string:
		ha.Write(z(a))
	case []byte:
		ha.Write(a)
	}
	return ha.Sum(buf)
}

// 64 hex chars
func asha256h(data any) s {
	return zh(asha256(data))
}

// string or bytes sha512 64 bytes
func asha512(data any, buf ...byte) (bs []byte) {
	ha := sha512.New()
	switch a := data.(type) {
	case string:
		ha.Write(z(a))
	case []byte:
		ha.Write(a)
	}
	return ha.Sum(buf)
}

// 128 hex chars
func asha512h(data any) s {
	return zh(asha512(data))
}

func hashd(v []byte) (ha d) {
	return d(hashu(v))
}

func hashu(v []byte) (ha u) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return hash
}

func hashu7(v []byte) (ha u) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return (hash << 8) >> 8
}

func hashu6(v []byte) (ha u) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return (hash << 16) >> 16
}

func hashu5(v []byte) (ha u) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return (hash << 24) >> 24
}

func hashu4(v []byte) (ha u4) {
	var hash, seed uint32 = leu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return hash
}

func hashu3(v []byte) (ha u4) {
	var hash, seed uint32 = leu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return (hash << 8) >> 8
}

func hashz8(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 56), byte(hash >> 48), byte(hash >> 40), byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz7(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 48), byte(hash >> 40), byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz6(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 40), byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz5(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz4(v []byte) (ha []byte) {
	var hash, seed uint32 = leu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return []byte{byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz3(v []byte) (ha []byte) {
	var hash, seed uint32 = leu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return []byte{byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

// calc bkdr hash uint64;
func ahashu(key any) (hash uint64) {
	var k z
	switch key.(type) {
	case z:
		k = key.(z)
	case s:
		k = z(key.(s))
	default:
		E("error type", tn(key))
	}
	seed := uint64(6400948604298263857)
	for i := 0; i < len(k); i++ {
		hash = (hash * seed) + uint64(k[i])
	}
	return hash
}

// calc bkdr hash 8 bytes;
func ahashz8(key any, buf []byte) (hashz []byte) {
	var k z
	switch key.(type) {
	case z:
		k = key.(z)
	case s:
		k = z(key.(s))
	default:
		E("error type", tn(key))
	}
	seed := uint64(2036606656180541346)
	hash := u0
	for i := 0; i < len(k); i++ {
		hash = (hash * seed) + uint64(k[i])
	}
	if buf != nil {
		hashz = buf
	} else {
		hashz = make([]byte, 8)
	}
	binary.BigEndian.PutUint64(hashz, hash)
	return hashz
}
func zhashh16(key any, buf []byte) (hashhex s) {
	return zh(ahashz8(key, buf))
}

// calc bkdr hash 16 bytes string;
func zhashus(key any) (hasret s) {
	var k z
	switch key.(type) {
	case z:
		k = key.(z)
	case s:
		k = z(key.(s))
	default:
		E("error type", tn(key))
	}
	seed := uint64(2036606656180541346)
	hash := u0
	for i := 0; i < len(k); i++ {
		hash = (hash * seed) + uint64(k[i])
	}
	return us(hash)
}

func Isrnd(vs []int) (ret []int) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func Usrnd(vs []uint) (ret []uint) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func dsrnd(vs []int64) (ret []int64) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func usrnd(vs []uint64) (ret []uint64) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func tsrnd[T any](vs []T) (ret []T) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

// http request parameter;
func RequestGetParam(r *http.Request, name string) string {
	value2 := r.PostFormValue(name)
	if len(value2) > 0 {
		return value2
	}
	result := r.URL.Query().Get(name)
	return result
}

// star match text algorith,;
func sm(expr, str string) bool {
	//*aa*bb*  match   ddfffaadfdfdabbddsaf
	if expr == "*" && str != "" {
		return true
	}
	var expri, i int = 0, 0
	if si(expr, "*") == -1 {
		wls := ssp(expr, " ")
		for _, word := range wls {
			if strings.Index(str, word) == -1 {
				return false
			}
		}
		return true
	}
	for i < len(str) {
		if expr[expri] == '*' {
			expri += 1
			//get expr next text
			textendpos := expri
			for j := expri; j < len(expr); j++ {
				if expr[j] == '*' {
					break
				}
				textendpos += 1
			}
			if textendpos-expri == 0 {
				return true
			}
			//zuntil text in str
			if i == len(str) {
				return false
			}
			bfndtext := false
			for j := i; j < len(str); j++ {
				if str[j:j+(textendpos-expri)] == expr[expri:expri+(textendpos-expri)] {
					i = j + textendpos - expri
					bfndtext = true
					break
				}
			}
			if bfndtext == false {
				return false
			}
			expri = textendpos
			if expri == len(expr) && i < len(str) {
				return false
			}
		} else {
			//get expr next text
			textendpos := expri
			for j := expri; j < len(expr); j++ {
				if expr[j] == '*' {
					break
				}
				textendpos += 1
			}
			if textendpos-expri == 0 {
				return true
			}
			//zuntil text in str
			if str[i:i+(textendpos-expri)] == expr[expri:expri+(textendpos-expri)] {
				i = i + textendpos - expri
				expri = textendpos
				if textendpos == len(expr) {
					if i != len(str) {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	if expri+1 == len(expr) && expr[len(expr)-1] == '*' {
		return true
	}
	if expri != len(expr) {
		return false
	}
	return true
}

// sort dir entrys by name
func soren(v []fs.DirEntry) {
	left := 0
	right := len(v) - 1
	if right <= left {
		return
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && scmp(v[j].Name(), temp.Name()) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && scmp(v[i].Name(), temp.Name()) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		soren(v[left:p])
	}
	if right-p > 1 {
		soren(v[p+1 : right+1])
	}
}

type DirEntryInfo struct {
	die fs.DirEntry
	fi  fs.FileInfo
}

// dir entry list to dir entry file info list
func defi(des []fs.DirEntry) (fis []*DirEntryInfo) {
	for _, die := range des {
		fi, fie := die.Info()
		if fie == nil {
			fis = append(fis, &DirEntryInfo{die: die, fi: fi})
		}
	}
	return fis
}

// sort dir entrys by size
func sorfis(v []*DirEntryInfo) (oens []*DirEntryInfo) {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && v[j].fi.Size() >= temp.fi.Size() {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && v[i].fi.Size() <= temp.fi.Size() {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		sorfis(v[left:p])
	}
	if right-p > 1 {
		sorfis(v[p+1 : right+1])
	}
	return v
}

// sort dir entrys by date
func sorfid(v []*DirEntryInfo) (oens []*DirEntryInfo) {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && v[j].fi.ModTime().Unix() >= temp.fi.ModTime().Unix() {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && v[i].fi.ModTime().Unix() <= temp.fi.ModTime().Unix() {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		sorfid(v[left:p])
	}
	if right-p > 1 {
		sorfid(v[p+1 : right+1])
	}
	return v
}

func appdir() string {
	appdir, _ := filepath.Abs(filepath.Dir(os.Args[0]))
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

//scookie:name=value;...
func scookies(cookiestr string) (cks []*http.Cookie) {
	cookiels := strings.Split(cookiestr, ";")
	for _, ck := range cookiels {
		ck = strings.Trim(ck, " \r\n\t")
		if strings.Index(ck, "=") != -1 {
			name := ck[:strings.Index(ck, "=")]
			val := ck[strings.Index(ck, "=")+1:]
			cks = append(cks, &http.Cookie{Name: name, Value: val, Domain: "", Path: "/", Expires: time.Now().Add(365 * 24 * time.Hour)})
		}
	}
	return cks
}

// return name=value;...
func cookiess(cks []*http.Cookie) (cookiestr string) {
	for _, ck := range cks {
		cookiestr += ck.String() + ";"
	}
	return cookiestr
}

func urlctt(url s) (ctt z) {
	post(url, nil, []string{"User-Agent", UserAgentRand(),
		"Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
		"Accept-Encoding", "gzip, deflate", //, br, zstd",
		"Accept-Language", "zh-CN,zh;q=0.8,zh-TW;q=0.7,zh-HK;q=0.5,en-US;q=0.3,en;q=0.2",
		"Connection", "keep-alive",
		"DNT", "1",
		"Host", UrlHome(url),
		"Priority", "u=0, i",
		"Sec-Fetch-Dest", "document",
		"Sec-Fetch-Mode", "navigate",
		"Sec-Fetch-Site", "none",
		"Sec-Fetch-User", "?1",
		"Upgrade-Insecure-Requests", "1",
	}, nil, 30*sec, 7200*sec, false, nil, nil, func(data []byte) error {
		ctt = append(ctt, data...)
		return nil
	}, nil, "")
	return ctt
}

// postdata group by name and data,data prefix "file://" is file; name has multi file add prefix "[]"; file data exsample: file://M:/sfsd/dsfdf/dsfdsf
func post(httpurl string, postdata []string, httpsendhead []string, cookie []*http.Cookie, contimeout, datatrantimeout time.Duration, onlyhead bool, checkheadf func(http.Header) bool, outbuf *bytes.Buffer, outf func(data []byte) error, speedf func(bs_sec, percent float64) error, proxyaddr string) (head http.Header, retcookie []*http.Cookie, httpretcode int, redilocation string) {
	if len(postdata)%2 != 0 {
		return http.Header{}, nil, 10, redilocation
	}
	if contimeout <= 0 {
		contimeout = 60 * time.Second
	}
	if datatrantimeout <= 0 {
		datatrantimeout = 36500 * 24 * 3600 * time.Second
	}
	var client *http.Client = nil
	if proxyaddr != "" {
		proxyURL, _ := url.Parse(proxyaddr)
		client = &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Dial: func(netw, addr string) (net.Conn, error) {
				c, err := net.DialTimeout(netw, addr, contimeout) //设置建立连接超时
				if err != nil {
					return nil, err
				}
				c.SetDeadline(time.Now().Add(datatrantimeout)) //设置发送接收数据超时
				return c, nil
			},
			Proxy: http.ProxyURL(proxyURL),
		},
		}
	} else {
		client = &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Dial: func(netw, addr string) (net.Conn, error) {
				c, err := net.DialTimeout(netw, addr, contimeout) //设置建立连接超时
				if err != nil {
					return nil, err
				}
				c.SetDeadline(time.Now().Add(datatrantimeout)) //设置发送接收数据超时
				return c, nil
			},
		},
		}
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		redilocation = req.URL.String()
		return nil
	}
	// Create buffer
	buf := &bytes.Buffer{} // caveat IMO dont use this for large files, \
	// create a tmpfile and assemble your multipart from there (not tested)
	w := multipart.NewWriter(buf)
	postdatai := 0
	zbuf := make([]byte, 256*1024)
	stepcnt := f0
	for postdatai < len(postdata) {
		if strings.HasPrefix(postdata[postdatai], "file://") && fie(postdata[postdatai][len("file://"):]) {
			stepcnt += 1
		}
		postdatai += 1
	}
	stepcnt += 1
	stepcur := f0
	postdatai = 0
	for postdatai < len(postdata) {
		if strings.HasPrefix(postdata[postdatai+1], "file://") && fie(postdata[postdatai+1][len("file://"):]) {
			postdata[postdatai+1] = postdata[postdatai+1][len("file://"):]
			// Create file field
			fw, err := w.CreateFormFile(postdata[postdatai], filepath.Base(postdata[postdatai+1])) //这里的file很重要，必须和服务器端的FormFile一致
			if err != nil {
				dpr("httpost multipart CreateFormFile error:", err)
				return http.Header{}, nil, 11, redilocation
			}
			fd, err := os.Open(postdata[postdatai+1])
			if err != nil {
				dpr("httpost os.Open Error:", err)
				return http.Header{}, nil, 12, redilocation
			}
			defer fd.Close()
			fdi, fdie := fd.Stat()
			if fdie == nil {
				prems := d0
				prebs := d0
				for i := d0; i < fdi.Size(); i += 256 * 1024 {
					rdl := d(256 * 1024)
					if i+rdl > fdi.Size() {
						rdl = fdi.Size() - i
					}
					_, rde := fd.Read(zbuf[:rdl])
					if rde == nil {
						_, wre := fw.Write(zbuf[:rdl])
						if wre == nil {
							dpr("httpost upload write to host error:", rde)
							return http.Header{}, nil, 13, redilocation
						}
						if nowmsec()-prems >= 3000 && speedf != nil {
							if speedf(f(i-prebs)/3, 100/stepcnt*stepcur+100/stepcnt*f(i)/f(fdi.Size())) != nil {
								return http.Header{}, nil, 14, redilocation
							}
							prems = nowmsec()
							prebs = i
						}
					} else {
						dpr("httpost upload read file error:", rde)
						return http.Header{}, nil, 15, redilocation
					}
				}
			}
			stepcur += 1
			speedf(0, 100/stepcnt*stepcur)
		} else {
			//other post data
			w.WriteField(postdata[postdatai], postdata[postdatai+1])
		}
		postdatai += 2
		if postdatai >= len(postdata) {
			break
		}
	}
	// Important if you do not close the multipart writer you will not have a
	// terminating boundry
	w.Close()
	request, err := http.NewRequest("POST",
		httpurl,
		buf)

	if err != nil {
		log.Println(err)
		return http.Header{}, nil, 16, redilocation
	}
	//cookie := &http.Cookie{Name: "userId", Value: strconv.Itoa(12345)}
	if cookie != nil {
		for _, ck := range cookie {
			request.AddCookie(ck) //request中添加cookie
		}
	}
	//设置request的header
	request.Header.Set("Content-Type", w.FormDataContentType())
	httpsendheadi := 0
	haveacceptencoding := false
	bsetuseragent := false
	for httpsendheadi < len(httpsendhead) {
		if httpsendhead[httpsendheadi] == "Accept-Encoding" {
			haveacceptencoding = true
		}
		if httpsendhead[httpsendheadi] == "User-Agent" {
			bsetuseragent = true
		}
		if httpsendhead[httpsendheadi+1] != "" {
			request.Header.Set(httpsendhead[httpsendheadi], httpsendhead[httpsendheadi+1])
		}
		httpsendheadi += 2
		if httpsendheadi >= len(httpsendhead) {
			break
		}
	}
	if bsetuseragent == false {
		request.Header.Set("User-Agent", UserAgentRand())
	}
	if haveacceptencoding == false {
		request.Header.Set("Accept-Encoding", "gzip,deflate")
	}

	response, err := client.Do(request)
	if err != nil {
		log.Println(err)
		return http.Header{}, nil, 17, redilocation
	}
	defer client.CloseIdleConnections()
	defer response.Body.Close()
	if checkheadf != nil {
		chrl := checkheadf(response.Header) //map[string][]string
		if chrl == false {
			return response.Header, response.Cookies(), response.StatusCode, redilocation
		}
	}
	if onlyhead {
		return response.Header, response.Cookies(), response.StatusCode, redilocation
	} else {
		if response.Header.Get("Content-Encoding") == "" {
			lengthstr := response.Header.Get("Content-Length")
			if lengthstr == "" {
				prems := d0
				prebs := d0
				i := d0
				for true {
					n, nerr := response.Body.Read(zbuf)
					if outbuf != nil {
						outbuf.Write(zbuf[:n])
					} else if outf != nil {
						wer := outf(zbuf[:n])
						if wer != nil {
							return response.Header, response.Cookies(), 18, redilocation
						}
					}
					i += d(n)
					if n <= 0 {
						if nerr != nil && nerr.Error() != "EOF" {
							dpr("nerr", n, nerr)
						}
						if speedf != nil {
							speedf(0, 1)
						}
						break
					}
					if nowmsec()-prems >= 3000 && speedf != nil {
						if speedf(f(i-prebs)/3, 100/stepcnt*stepcur) != nil {
							return response.Header, response.Cookies(), 19, redilocation
						}
						prems = nowmsec()
						prebs = i
					}
				}
				return response.Header, response.Cookies(), response.StatusCode, redilocation
			} else {
				length := sd(lengthstr)
				if length != 0 {
					prems := d0
					prebs := d0
					for i := d0; i < length; {
						n, nerr := response.Body.Read(zbuf)
						if outbuf != nil {
							outbuf.Write(zbuf[:n])
						} else if outf != nil {
							wer := outf(zbuf[:n])
							if wer != nil {
								return response.Header, response.Cookies(), 20, redilocation
							}
						}
						i += d(n)
						if n <= 0 {
							if nerr != nil && nerr.Error() != "EOF" {
								dpr("nerr", n, nerr)
							}
							if speedf != nil {
								speedf(0, 1)
							}
							break
						}
						if nowmsec()-prems >= 3000 && speedf != nil {
							if speedf(f(i-prebs)/3, 100/stepcnt*stepcur+100/stepcnt*f(i)/f(length)) != nil {
								return response.Header, response.Cookies(), 21, redilocation
							}
							prems = nowmsec()
							prebs = i
						}
					}
					return response.Header, response.Cookies(), response.StatusCode, redilocation
				} else {
					prems := d0
					prebs := d0
					i := d0
					for true {
						n, nerr := response.Body.Read(zbuf)
						if outbuf != nil {
							outbuf.Write(zbuf[:n])
						} else if outf != nil {
							wer := outf(zbuf[:n])
							if wer != nil {
								return response.Header, response.Cookies(), 22, redilocation
							}
						}
						i += d(n)
						if n <= 0 {
							if nerr != nil && nerr.Error() != "EOF" {
								dpr("nerr", n, nerr)
							}
							stepcur += 1
							if speedf != nil {
								speedf(0, 1)
							}
							break
						}
						if nowmsec()-prems >= 3000 && speedf != nil {
							speedf(f(i-prebs)/3, 100/stepcnt*stepcur)
							prems = nowmsec()
							prebs = i
						}
					}
					return response.Header, response.Cookies(), response.StatusCode, redilocation
				}
			}
		} else {
			data, err := ioutil.ReadAll(response.Body)
			if err == nil {
				var undata []byte
				cttenna := strings.ToLower(response.Header.Get("Content-Encoding"))
				switch cttenna {
				case "gzip":
					undata = degz(data, zbuf)
				case "deflate":
					undata = deflate(data, zbuf)
				default:
					if outbuf != nil {
						outbuf.Write(data)
					} else if outf != nil {
						wer := outf(data)
						if wer != nil {
							return response.Header, response.Cookies(), 23, redilocation
						}
					}
					return response.Header, response.Cookies(), 24, redilocation
				}
				if outbuf != nil {
					outbuf.Write(undata)
				} else if outf != nil {
					wer := outf(undata)
					if wer != nil {
						return response.Header, response.Cookies(), 25, redilocation
					}
				}
				return response.Header, response.Cookies(), response.StatusCode, redilocation
			} else {
				return response.Header, response.Cookies(), 26, redilocation
			}
		}
	}
}

func HtmlScriptUntilEnd(src []CodeChar, p int, et string) (np int, err error) {
	np = p
	for np < len(src) {
		switch src[np] {
		case '(':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, ")")
			}
		case '[':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "]")
			}
		case '{':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "}")
			}
		case ')':
			if et == ")" {
				return np + 1, nil
			} else {
				np += 1
			}
		case ']':
			if et == "]" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '}':
			if et == "}" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '\'':
			if et == "'" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "\"") {
				np, err = HtmlScriptUntilEnd(src, np, "'")
			}
		case '"':
			if et == "\"" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "\"")
			}
		case '`':
			if et == "`" {
				return np + 1, nil
			}
			np += 1
			if !(et == "\"" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "`")
			}
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			np += 1
			if et == "\"" {
				switch src[np] {
				case 'x':
					np += 3
				case 'u':
					np += 9
				case 'h':
					np += 3
				case 't':
					np += 1
				case 'r':
					np += 1
				case 'n':
					np += 1
				case '\'':
					np += 1
				case '"':
					np += 1
				case '\\':
					np += 1
				case 'd': //regex \d
					np += 1
				case 's': //regex \s
					np += 1
				case 'p': //regex \p{HAN} \p{PUNCT}
					np += 1
				default:
					return np, errors.New("error at:" + Is(np) + " unknow to escape char:" + s([]byte{src[np]}))
				}
			}
		case '/':
			if np+1 < len(src) && src[np+1] == '/' {
				for np < len(src) && src[np] != '\n' {
					np += 1
				}
			} else if np+1 < len(src) && src[np+1] == '*' {
				np += 2
				for np+1 < len(src) && !(src[np] == '*' && src[np+1] == '/') {
					np += 1
				}
			}
		case '<':
			np += 1
			if !(et == "\"") {
				for np < len(src) && (src[np] == ' ' || src[np] == '\t' || src[np] == '\n') {
					np += 1
				}
				if np < len(src) && src[np] == '/' {
					tag := []byte{}
					for np < len(src) && (src[np] >= 'a' && src[np] <= 'z' || src[np] >= 'A' && src[np] <= 'Z') {
						tag = append(tag, src[np])
						np += 1
					}
					if slo(s(tag)) == "script" {
						for np < len(src) && src[np] != '>' {
							np += 1
						}
						if np < len(src) && src[np] == '>' {
							return np + 1, nil
						} else {
							return len(src), nil
						}
					}
				}
			}
		default:
			np += 1
		}
		if err != nil {
			return np, err
		}
		if bytes.HasPrefix(src[np:], z(et)) {
			return np + len(et), nil
		}
	}
	return np, err
}

// p tag < start
func HtmlUntilTagEnd(src []CodeChar, p int, et string) (np int, err error) {
	np = p
	for np < len(src) {
		switch src[np] {
		case '(':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlUntilTagEnd(src, np, ")")
			}
		case '[':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlUntilTagEnd(src, np, "]")
			}
		case '{':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlUntilTagEnd(src, np, "}")
			}
		case ')':
			if et == ")" {
				return np + 1, nil
			} else {
				np += 1
			}
		case ']':
			if et == "]" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '}':
			if et == "}" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '\'':
			if et == "'" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "\"") {
				np, err = HtmlScriptUntilEnd(src, np, "'")
			}
		case '"':
			if et == "\"" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "\"")
			}
		case '`':
			if et == "`" {
				return np + 1, nil
			}
			np += 1
			if !(et == "\"" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "`")
			}
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			np += 1
			if et == "\"" {
				switch src[np] {
				case 'x':
					np += 3
				case 'u':
					np += 9
				case 'h':
					np += 3
				case 't':
					np += 1
				case 'r':
					np += 1
				case 'n':
					np += 1
				case '\'':
					np += 1
				case '"':
					np += 1
				case '\\':
					np += 1
				case 'd': //regex \d
					np += 1
				case 's': //regex \s
					np += 1
				case 'p': //regex \p{HAN} \p{PUNCT}
					np += 1
				default:
					return np, errors.New("error at:" + Is(np) + " unknow to escape char:" + s([]byte{src[np]}))
				}
			}
		case '/':
			if np+1 < len(src) && src[np+1] == '/' {
				for np < len(src) && src[np] != '\n' {
					np += 1
				}
			} else if np+1 < len(src) && src[np+1] == '*' {
				np += 2
				for np+1 < len(src) && !(src[np] == '*' && src[np+1] == '/') {
					np += 1
				}
			}
		case '<':
			np += 1
			if !(et == "\"" || et == "`") {
				for np < len(src) && (src[np] == ' ' || src[np] == '\t' || src[np] == '\n') {
					np += 1
				}
				tag := []byte{}
				for np < len(src) && (src[np] >= 'a' && src[np] <= 'z' || src[np] >= 'A' && src[np] <= 'Z') {
					tag = append(tag, src[np])
					np += 1
				}
				if len(tag) > 0 {
					if slo(s(tag)) != "script" {
						np, err = HtmlUntilTagEnd(src, np, s(tag))
					} else {
						np, err = HtmlScriptUntilEnd(src, np, "")
					}
				} else {
					if np < len(src) && src[np] == '/' {
						np += 1
						for np < len(src) && (src[np] == ' ' || src[np] == '\t' || src[np] == '\n') {
							np += 1
						}
						tag := []byte{}
						for np < len(src) && (src[np] >= 'a' && src[np] <= 'z' || src[np] >= 'A' && src[np] <= 'Z') {
							tag = append(tag, src[np])
							np += 1
						}
						if s(tag) == et {
							for np < len(src) && src[np] != '>' {
								np += 1
							}
							if np < len(src) && src[np] == '>' {
								return np + 1, nil
							} else {
								return len(src), nil
							}
						}
					}
				}
			}
		default:
			np += 1
		}
		if err != nil {
			return np, err
		}
		if bytes.HasPrefix(src[np:], z(et)) {
			return np + len(et), nil
		}
	}
	return np, err
}

// url remove all svript;
func htmlRmScript(pagectt []byte) []byte {
	ind := regexp.MustCompile("(?ism)<noscript[^>]*>.*?</noscript>)").FindIndex(pagectt)
	if len(ind) == 2 {
		pagectt = append(pagectt[0:ind[0]], pagectt[ind[1]:]...)
	}
	for true {

		scriptpos := bytes.Index(pagectt, []byte("<script"))
		if scriptpos != -1 {
			scriptposbackup := scriptpos
			bokbreak := false
			for scriptpos < len(pagectt) {
				if pagectt[scriptpos] == '"' {
					scriptpos += 1
					for scriptpos < len(pagectt) {
						if pagectt[scriptpos] == '\\' {
							scriptpos += 2
						} else if pagectt[scriptpos] != '"' {
							scriptpos += 1
						} else {
							scriptpos += 1
							break
						}
					}
				} else if pagectt[scriptpos] == '\'' {
					scriptpos += 1
					for scriptpos < len(pagectt) {
						if pagectt[scriptpos] == '\\' {
							scriptpos += 2
						} else if pagectt[scriptpos] != '\'' {
							scriptpos += 1
						} else {
							scriptpos += 1
							break
						}
					}
				} else if pagectt[scriptpos] == '`' {
					scriptpos += 1
					for scriptpos < len(pagectt) {
						if pagectt[scriptpos] == '\\' {
							scriptpos += 2
						} else if pagectt[scriptpos] != '`' {
							scriptpos += 1
						} else {
							scriptpos += 1
							break
						}
					}
				} else {
					scriptpos += 1
					if scriptpos+len("</script>") < len(pagectt) && bytes.Compare(pagectt[scriptpos:scriptpos+len("</script>")], []byte("</script>")) == 0 {
						pagectt = append(pagectt[:scriptposbackup], pagectt[scriptpos+len("</script>"):]...)
						bokbreak = true
						break
					}
				}
			}
			if bokbreak == false && scriptpos >= len(pagectt) {
				pagectt = pagectt[:scriptposbackup]
				break
			}
		} else {
			break
		}
	}
	return pagectt
}

// tag_attr_regex:regex group 1 tagname, 2 attrname, 3 attrdata;
// url find tag attribute data;
// return group data:url_no_anchor, tag_name, attrib_name;
func htmlFindAttr(pageurl string, htmlctt_no_script []byte, tag_attr_regex *regexp.Regexp, attrdataurl bool, urltolocal func(string) string, tagattrdata *[][]string) (htmlcttnew []byte) {
	//loop find all tag and attr and data
	maes := tag_attr_regex.FindAllSubmatchIndex(htmlctt_no_script, -1)
	for i := len(maes) - 1; i >= 0; i -= 1 {
		tagname := string(htmlctt_no_script[maes[i][2]:maes[i][3]])
		attrname := string(htmlctt_no_script[maes[i][4]:maes[i][5]])
		urlstr := string(htmlctt_no_script[maes[i][6]:maes[i][7]])
		urlstr = strings.Trim(urlstr, "\r\n\t ")
		fmt.P("urlstr", urlstr)
		if len(urlstr) > 0 {
			ued := -1
			url := ""
			if urlstr[0] == '\'' {
				if strings.Index(urlstr[1:], "'") != -1 {
					ued = strings.Index(urlstr[1:], "'")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], " ") != -1 {
					ued = strings.Index(urlstr[1:], " ")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], ">") != -1 {
					ued = strings.Index(urlstr[1:], ">")
					url = urlstr[1 : ued+1]
				}
			} else if urlstr[0] == '"' {
				if strings.Index(urlstr[1:], "\"") != -1 {
					ued = strings.Index(urlstr[1:], "\"")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], " ") != -1 {
					ued = strings.Index(urlstr[1:], " ")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], ">") != -1 {
					ued = strings.Index(urlstr[1:], ">")
					url = urlstr[1 : ued+1]
				}
			} else {
				if strings.Index(urlstr[1:], " ") != -1 && strings.Index(urlstr[1:], ">") != -1 {
					if strings.Index(urlstr[1:], " ") < strings.Index(urlstr[1:], ">") {
						ued = strings.Index(urlstr[1:], " ")
						url = urlstr[1 : ued+1]
					} else {
						ued = strings.Index(urlstr[1:], ">")
						url = urlstr[1 : ued+1]
					}
				} else if strings.Index(urlstr[1:], " ") != -1 {
					ued = strings.Index(urlstr[1:], " ")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], ">") != -1 {
					ued = strings.Index(urlstr[1:], ">")
					url = urlstr[1 : ued+1]
				}
			}
			if len(url) > 0 {
				if attrdataurl {
					fullurl := UrlAbs(url, pageurl)
					if strings.Index(fullurl, "#") != -1 {
						fullurl = fullurl[0:strings.Index(fullurl, "#")]
					}
					dpr("url, pageurl", url, pageurl, "fullurl", fullurl)
					*tagattrdata = append(*tagattrdata, []string{fullurl, tagname, attrname})
				} else {
					*tagattrdata = append(*tagattrdata, []string{url, tagname, attrname})
				}

				if urltolocal != nil {
					urllocal := urltolocal(url)
					dpr(url, urllocal)
					ed := zclo(htmlctt_no_script[maes[i][7]:])
					htmlctt_no_script = append(htmlctt_no_script[0:maes[i][6]], z(urlstr[:1]+urllocal+urlstr[ued:])...)
					htmlctt_no_script = append(htmlctt_no_script, ed...)
				}

			}
		}
	}
	return htmlctt_no_script
}

var htmllinksres = []*regexp.Regexp{regexp.MustCompile("(?ism)<\\s*(a)\\s+[^>]*?(href)\\s*=(.*?)<\\s*/\\s*a\\s*>"), regexp.MustCompile("(?ism)<\\s*(img)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(frame)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(iframe)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(source)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(embed)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(object)\\s+[^>]*?(data)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(audio)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(video)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(link)\\s+[^>]*?(href)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(script)\\s+[^>]*?(src)\\s*=([^>]*)>")}

// html get all links;
// return group name order:url_no_anchor, tagname, attrname
func htmllinks(pageurl string, htmlctt_no_script []byte, urltolocal func(s) s) (totalnewurl [][]string, htmlcttnew z) {
	var scriptfindurlre *regexp.Regexp = regexp.MustCompile(`(?ism)document\.location\.href\s*=\s*(['"][^<>\\\\ '"\(\)\n\r\t]+['"])`)
	maes := scriptfindurlre.FindAllSubmatchIndex(htmlctt_no_script, -1)
	for i := len(maes) - 1; i >= 0; i -= 1 {
		mastr := string(htmlctt_no_script[maes[i][2]:maes[i][3]])
		urlstr := strings.Trim(mastr, " \r\n\t")
		urlstr = strings.ReplaceAll(urlstr, "\\/", "/")
		if strings.Index(urlstr, "\n") != -1 {
			continue
		}
		if len(urlstr) >= 512 {
			continue
		}
		urlstr = strings.Trim(urlstr[:], "\r\n\t ")
		if len(urlstr) > 0 {
			if urlstr[0] == '\'' {
				urlstr = urlstr[1:]
				if strings.Index(urlstr, "'") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, "'")]
				} else if strings.Index(urlstr, " ") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, " ")]
				} else if strings.Index(urlstr, ">") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, ">")]
				}
			} else if urlstr[0] == '"' {
				urlstr = urlstr[1:]
				if strings.Index(urlstr, "\"") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, "\"")]
				} else if strings.Index(urlstr, " ") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, " ")]
				} else if strings.Index(urlstr, ">") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, ">")]
				}
			} else {
				if strings.Index(urlstr, " ") != -1 && strings.Index(urlstr, ">") != -1 {
					if strings.Index(urlstr, " ") < strings.Index(urlstr, ">") {
						urlstr = urlstr[0:strings.Index(urlstr, " ")]
					} else {
						urlstr = urlstr[0:strings.Index(urlstr, ">")]
					}
				} else if strings.Index(urlstr, " ") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, " ")]
				} else if strings.Index(urlstr, ">") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, ">")]
				}
			}
			if len(urlstr) > 0 {
				fullurl := UrlAbs(urlstr, pageurl)
				if len(fullurl) < 512 && strings.HasPrefix(fullurl, "http://") || strings.HasPrefix(fullurl, "https://") {
					noanchorurl := fullurl
					if strings.Index(noanchorurl, "#") != -1 {
						noanchorurl = noanchorurl[0:strings.Index(noanchorurl, "#")]
					}
					totalnewurl = append(totalnewurl, []string{string(noanchorurl), "script", "document.location.href"})
				}
			}
		}
	}

	for tagreattri := 0; tagreattri < len(htmllinksres); tagreattri += 1 {
		htmlctt_no_script = htmlFindAttr(pageurl, htmlctt_no_script, htmllinksres[tagreattri], true, urltolocal, &totalnewurl)
		tagreattri += 1
		if tagreattri >= len(htmllinksres) {
			break
		}
	}
	return totalnewurl, htmlctt_no_script
}

// name funcs
// name funcs
// name check
func nack(name s) (o bool) {
	return regexp.MustCompile("[_a-zA-Z{Han}][_a-zA-Z{Han}0-9]*").MatchString(name)
}

// name std
func nastd(name s) (o s) {
	o = regexp.MustCompile("[^_a-zA-Z{Han}0-9]*").ReplaceAllString(name, "")
	if isd(o[0]) {
		o = "_" + o
	}
	return o
}

// name encode;
func naen(nameraw string) string {
	var newnbs []byte
	for i := 0; i < len(nameraw); i += 1 {
		if !(nameraw[i] == '_' || nameraw[i] >= 'a' && nameraw[i] <= 'z' || nameraw[i] >= 'A' && nameraw[i] <= 'Z' || nameraw[i] >= '0' && nameraw[i] <= '9') { //}|| nameraw[i] == '\\' || nameraw[i] == '/' || nameraw[i] == '|' || nameraw[i] == ':' || nameraw[i] == '*' || nameraw[i] == '?' || nameraw[i] == '<' || nameraw[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", nameraw[i]))...)
		} else {
			newnbs = append(newnbs, nameraw[i])
		}
	}
	return string(newnbs)
}

//var filenamestdre *regexp.Regexp = regexp.MustCompile("[ \\r\\t\\n:\\?\\\\\\/\\\"<>\\|\\*]+")

// // name std;
// func nastd(name string) string {
// 	nname := filenamestdre.ReplaceAllString(name, " ")
// 	newname := strings.Trim(nname, " \r\n\t")
// 	newname = strings.TrimRight(nname, ".")
// 	var newnbs []byte
// 	for i := 0; i < len(newname); i += 1 {
// 		if newname[i] >= 0 && newname[i] < 32 || newname[i] == 127 { //}|| newname[i] == '\\' || newname[i] == '/' || newname[i] == '|' || newname[i] == ':' || newname[i] == '*' || newname[i] == '?' || newname[i] == '<' || newname[i] == '>' {
// 			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", newname[i]))...)
// 		} else {
// 			newnbs = append(newnbs, newname[i])
// 		}
// 	}
// 	return strings.Trim(string(newnbs), " \r\n\t")
// }

// url string encode
func urlenc(name string) string {
	newnbs := z{}
	i := 0
	if len(name) > 0 && name[len(name)-1] == '.' {
		name = name[:len(name)-1] + fmt.Sprintf("%%%02x", '.')
	}
	for ; i < len(name); i += 1 {
		if name[i] >= 0 && name[i] < 32 || name[i] == 127 || name[i] == '\\' || name[i] == '/' || name[i] == '|' || name[i] == ':' || name[i] == '*' || name[i] == '?' || name[i] == '<' || name[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		} else if name[i] == '%' {
			newnbs = append(newnbs, []byte("%%")...)
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	if len(name) > 0 && name[0] == ' ' {
		newnbs = append([]byte("%20"), newnbs[1:]...)
	}
	if len(name)-1 >= 0 && name[len(name)-1] == ' ' {
		newnbs = append(newnbs[:len(newnbs)-1], []byte("%20")...)
	}
	rightdotcnt := 0
	for i := len(newnbs) - 1; i >= 0; i-- {
		if newnbs[i] == '.' {
			rightdotcnt += 1
		} else {
			break
		}
	}
	if rightdotcnt > 0 {
		newnbs = newnbs[:len(newnbs)-rightdotcnt]
		for i := 0; i < rightdotcnt; i++ {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		}
	}
	return string(newnbs)
}

// url string decode
func urldec(name string) string {
	newnbs := []byte{}
	for i := 0; i < len(name); i += 1 {
		if name[i] == '%' {
			if i+1 < len(name) && name[i+1] == '%' {
				newnbs = append(newnbs, '%')
				i += 1
			} else if i+3 <= len(name) {
				hex := name[i+1 : i+3]
				val, vale := strconv.ParseInt(hex, 16, 32)
				if vale == nil {
					newnbs = append(newnbs, byte(val))
					i += 2
				} else {
					newnbs = append(newnbs, '%')
				}
			} else {
				newnbs = append(newnbs, '%')
			}
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	return string(newnbs)
}

// url to file path
func urfp(url s) s {
	ls := ssp(url, "/")
	for i, v := range ls {
		ls[i] = urlenc(v)
	}
	if len(ls) > 0 && ls[len(ls)-1] == "" {
		ls = append(ls, "index.html")
	}
	return strings.Join(ls, "/")
}

// http url 抓取;linksm byte 0 no_download, 1 downloaded;
func httpSpider(linksm map[s]byte, down_url_regex s, savepath s, stop *bool, exist_skip bool) {
	down_url_regexre := regexp.MustCompile(down_url_regex)
	savepath = distd(savepath)
	pret := nowsec()
	for true {
		passcnt := 0
		for url, state := range linksm {
			if state != 0 {
				passcnt += 1
				continue
			}
			if nowsec()-pret > 10*60 {
				fiwmap(savepath+"wu_spidertask.urls", linksm)
			}
			up := savepath + urfp(url)
			outbf := bytes.NewBuffer(nil)
			trycnt := 0
			speedf := func(bps, pt float64) error {
				dpr("speed", sihu(bps)+"/s", "percent", frs(pt, 2)+"%")
				if stop != nil {
					if *stop == true {
						return errors.New("need stop error")
					}
				}
				return nil
			}
			if exist_skip && fie(up) {
				continue
			}
		retry:
			dpr("download", url)
			head, _, hcode, _ := post(url, nil, []s{"User-Agent", useragent}, nil, D32s, D32m, false, nil, outbf, nil, speedf, "")
			if hcode != 200 {
				if hcode < 100 {
					dpr("download error code", hcode)
					if stop != nil && *stop {
						break
					}
					time.Sleep(D32s)
					if stop != nil && *stop {
						break
					}
					goto retry
				} else {
					trycnt += 1
					if stop != nil && *stop {
						break
					}
					time.Sleep(D32s)
					if stop != nil && *stop {
						break
					}
					if trycnt < 3 { //<3 3 times;
						goto retry
					}
				}
			}
			dpr("download html size", len(outbf.Bytes()))
			if sii(head.Get("Content-Type"), "text/html") != -1 {
				dpr("htmlRmScript")
				outz := htmlRmScript(outbf.Bytes())
				dpr("htmllinks")
				links, newctt := htmllinks(url, outz, func(v s) s {
					return parel(v, up)
				})
				dpr("links count", len(links))
				for _, u := range links {
					if linksm[u[0]] == 0 {
						if down_url_regexre.MatchString(u[0]) {
							linksm[u[0]] = 0
						}
					}
				}
				fiw(up, newctt)
				linksm[url] = 1
				dpr("html write to file", up)
				break
			} else {
				fiw(up, outbf.Bytes())
				linksm[url] = 1
				dpr("html write to file", up)
			}
		}
		if stop != nil && *stop {
			break
		}
		if passcnt == len(linksm) {
			break
		} else {
			dpr("downloaded count", passcnt)
		}
	}
	fiwmap(savepath+"wu_spidertask.urls", linksm)
}

func absI(i I) I {
	if i < 0 {
		return -i
	}
	return i
}

func absd(i d) d {
	if i < 0 {
		return -i
	}
	return i
}

func absd4(i d4) d4 {
	if i < 0 {
		return -i
	}
	return i
}

func absd2(i d2) d2 {
	if i < 0 {
		return -i
	}
	return i
}

func absdd(i dd) dd {
	if i < 0 {
		return -i
	}
	return i
}

// byte is alpha to lower
func btlo(bt byte) (out byte) {
	if bt >= 'A' && bt <= 'Z' {
		return bt + 32
	}
	return bt
}

// string index insnsitive
func sii(v, f s) int {
	fi := 0
	if len(f) > 0 {
		for i := 0; i < len(v); i += 1 {
			switch btlo(v[i]) - btlo(f[fi]) {
			case 0:
				fi += 1
				if fi == len(f) {
					return i + 1 - len(f)
				}
			default:
				fi = 0
			}
		}
	}
	return -1
}

// bytes index insesitive
func zii(v, f z) int {
	fi := 0
	if len(f) > 0 {
		for i := 0; i < len(v); i += 1 {
			switch btlo(v[i]) - btlo(f[fi]) {
			case 0:
				fi += 1
				if fi == len(f) {
					return i + 1 - len(f)
				}
			default:
				fi = 0
			}
		}
	}
	return -1
}

// string index insesitive -1 return 0
func sii0(v, f s) int {
	fi := sii(v, f)
	if fi == -1 {
		return 0
	}
	return fi
}

// string index insesitive -1 return find max length
func siim(v, f s) int {
	fi := sii(v, f)
	if fi == -1 {
		return len(f)
	}
	return fi
}

// url data encode;
func uden(urldara string) string {
	for i := len(urldara) - 1; i >= 0; i-- {
		if urldara[i] >= 0 && urldara[i] <= 32 || urldara[i] >= 128 || urldara[i] == '/' || urldara[i] == '\\' || urldara[i] == ':' || urldara[i] == '?' || urldara[i] == '"' || urldara[i] == '%' || urldara[i] == '&' || urldara[i] == '=' || urldara[i] == '$' || urldara[i] == '#' || urldara[i] == '^' || urldara[i] == '{' || urldara[i] == '}' || urldara[i] == ',' || urldara[i] == ';' || urldara[i] == '+' {
			urldara = urldara[:i] + "%" + fmt.Sprintf("%02x", urldara[i]) + urldara[i+1:]
		}
	}
	return urldara
}

// url data decode
func udde(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '%' && i+3 <= len(name) && (name[i+1] >= '0' && name[i+1] <= '9' || name[i+1] >= 'a' && name[i+1] <= 'f' || name[i+1] >= 'A' && name[i+1] <= 'F') && (name[i+2] >= '0' && name[i+2] <= '9' || name[i+2] >= 'a' && name[i+2] <= 'f' || name[i+2] >= 'A' && name[i+2] <= 'F') {
			val, vale := strconv.ParseInt(name[i : i+3][1:], 16, 32)
			if vale == nil {
				name = name[:i] + string([]byte{byte(val)}) + name[i+3:]
			}
		}
	}
	return name
}

// url encode;
func urlen(url string) string {
	ls := strings.Split(url, "/")
	ns := []z{}
	for _, ud := range ls {
		udn := z{}
		udst := 0
		for {
			pc := strings.IndexAny(ud[udst:], "?&=;#/")
			if pc == -1 {
				udn = append(udn, z(uden(ud[udst:]))...)
				break
			}
			udn = append(udn, z(uden(ud[udst:udst+pc]))...)
			udn = append(udn, ud[udst+pc])
			udst = udst + pc + 1
		}
		ns = append(ns, udn)
	}
	return string(bytes.Join(ns, z("/")))
}

// url decode
func urlde(url string) string {
	ls := strings.Split(url, "/")
	ns := []z{}
	for _, ud := range ls {
		udn := z{}
		udst := 0
		for {
			pc := strings.IndexAny(ud[udst:], "?&=;#/")
			if pc == -1 {
				udn = append(udn, z(udde(ud[udst:]))...)
				break
			}
			udn = append(udn, z(udde(ud[udst:udst+pc]))...)
			udn = append(udn, ud[udst+pc])
			udst = udst + pc + 1
		}
		ns = append(ns, udn)
	}
	return string(bytes.Join(ns, z("/")))
}

// url std;
func ustd(url string) string {
	url = url[:sim(url, "#")]
	p0 := si(url, "://")
	if p0 != -1 {
		p1 := si(url[p0+3:], "/")
		if p1 == -1 {
			return slo(url[:p0+3]) + slo(url) + "/"
		} else {
			return slo(url[:p0+3]) + slo(url[p0+3:][:p1]) + regexp.MustCompile("[/]+").ReplaceAllString(url[p0+3:][p1:], "/")
		}
	} else {
		p1 := si(url, "/")
		if p1 == -1 {
			return "https://" + slo(url) + "/"
		} else {
			return "https://" + slo(url[:p1]) + regexp.MustCompile("[/]+").ReplaceAllString(url[p1:], "/")
		}
	}
}

func UrlHostReverse(url []byte) (out []byte) {
	//https://
	for i := 0; i < len(url); i += 1 {
		foundh := 0
		if zprei(url[i:], []byte("http://")) {
			foundh = 7
		} else if zprei(url[i:], []byte("https://")) {
			foundh = 8
		}
		if foundh > 0 {
			ust := i
			i += foundh
			segs := [][]byte{}
			beg := i
			st := i
			semi_gt_dot := 0
			for ; i < len(url); i += 1 {
				if url[i] == '.' {
					segs = append(segs, url[st:i])
					st = i + 1
				} else if url[i] == ':' {
					if len(segs) > 0 {
						semi_gt_dot = 1
					} else {
						semi_gt_dot = -1
					}
					segs = append(segs, url[st:i])
					st = i + 1
				} else if url[i] == '/' {
					segs = append(segs, url[st:i])
					break
				}
			}
			segs2 := [][]byte{}
			for i := len(segs) - 1; i >= 0; i -= 1 {
				segs2 = append(segs2, segs[i])
			}
			if semi_gt_dot == 0 {
				copy(url[beg:i], zjoin(segs2, '.'))
				zlo(url[ust:i])
				return url
			} else if semi_gt_dot == 1 {
				var rl []byte
				for i := 0; i < len(segs2); i += 1 {
					rl = append(rl, segs2[i]...)
					if i < len(segs2)-1 {
						if i == 0 {
							rl = append(rl, ':')
						} else {
							rl = append(rl, '.')
						}
					}
				}
				copy(url[beg:i], rl)
				zlo(url[ust:i])
				return url
			} else if semi_gt_dot == -1 {
				var rl []byte
				for i := 0; i < len(segs2); i += 1 {
					rl = append(rl, segs2[i]...)
					if i < len(segs2)-1 {
						if i == len(segs2)-2 {
							rl = append(rl, ':')
						} else {
							rl = append(rl, '.')
						}
					}
				}
				copy(url[beg:i], rl)
				zlo(url[ust:i])
				return url
			}
		}
	}
	return url
}

var homeurlre = regexp.MustCompile("(?is)^http[s]?://[a-zA-Z0-9\\-]+([.][a-zA-Z0-9\\-]+)+(:[0-9]{1,5})?/?$")

// is home url;
func IsHomeUrl(url string) bool {
	if homeurlre.MatchString(url) {
		return true
	}
	return false
}

// url home;
func UrlHome(url string) string {
	url = url[:sim(url, "#")]
	p0 := si(url, "://")
	if p0 != -1 {
		p1 := si(url[p0+3:], "/")
		if p1 == -1 {
			return slo(url[:p0+3]) + slo(url) + "/"
		} else {
			return slo(url[:p0+3]) + slo(url[p0+3:][:p1+1])
		}
	} else {
		p1 := si(url, "/")
		if p1 == -1 {
			return "https://" + slo(url) + "/"
		} else {
			return "https://" + slo(url[:p1+1])
		}
	}
}

// url home;
func UrlHost(url []byte) (host []byte) {
	ssi := zi(url, []byte("://"))
	si := zi(url[8:], z("/"))
	if ssi != -1 && si != -1 {
		return url[ssi+3 : 8+si]
	} else if ssi != -1 {
		return url[ssi+3:]
	} else if si != -1 {
		return url[:8+si]
	} else {
		return url
	}
}

func DomainAllExts() (out []string) {
	for ext1, _ := range domainexts {
		for ext2, _ := range domainexts {
			out = append(out, "."+ext1+"."+ext2)
		}
	}
	for ext, _ := range domainexts {
		out = append(out, "."+ext)
	}
	return out
}

func UrlDomain(url []byte) (domain []byte) {
	ssi := zi(url, []byte("://"))
	si := zi(url[ssi+3:], []byte{'/'})
	if si != -1 {
		ed := len(url[:ssi+3+si])
		dotcnt := 0
		for i := ed - 1; i >= 0; i -= 1 {
			if url[i] == '.' {
				if dotcnt < 2 && domainexts[s(url[i+1:ed])] {
					dotcnt += 1
					ed = i
				} else {
					return url[i+1 : len(url[:ssi+3+si])]
				}
			} else if dotcnt == 0 && url[i] == ':' {
				si = i - (ssi + 3)
				ed = i
			} else if url[i] == '/' {
				if ssi+3+si >= 0 {
					return url[i+3 : len(url[:ssi+3+si])]
				} else {
					dpr("url have error", s(url))
					break
				}
			}
		}
	}
	return nil
}

// get ip v4 string;
func ip(a any) s {
	switch a.(type) {
	case s:
		return regexp.MustCompile("[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}").FindString(a.(s))
	case z:
		return regexp.MustCompile("[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}").FindString(s(a.(z)))
	case u4:
		return fmt.Sprintf("%d.%d.%d.%d", itg[u4](a.(u4), 0, 8), itg[u4](a.(u4), 8, 8), itg[u4](a.(u4), 16, 8), itg[u4](a.(u4), 24, 8))
	default:
		E("type error:", tn(a), a)
	}
	return ""
}

// encode base64;
func b64(a any) s {
	switch a.(type) {
	case s:
		base64.StdEncoding.EncodeToString([]byte(a.(s)))
	case z:
		base64.StdEncoding.EncodeToString([]byte(a.(z)))
	default:
		E("type error", tn(a), a)
	}
	return ""
}

// decode base64
func deb64(a any) s {
	switch a.(type) {
	case s:
		base64.StdEncoding.DecodeString(a.(s))
	case z:
		base64.StdEncoding.DecodeString(s(a.(z)))
	default:
		E("type error", tn(a), a)
	}
	return ""
}

var z64enmap = []byte{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z', 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z', '_', '.'}

func zenb64(v z) (out z) { //bytes encode to base64;
	n := idc(len(v)*8, 6)
	tail := d(len(v)*8) % 6
	out = make(z, 0, n)
	if tail != 0 {
		v1 := zgetd(v, 0, tail)
		out = append(out, byte(z64enmap[v1]))
	}
	//wpr("encode base64 bytes", v, out)
	for i := tail; i < d(len(v)*8); i += 6 {
		v1 := zgetd(v, i, i+6)
		//wpr("i, i+6", len(v), i, i+6, "v1", v1, "out", out)
		out = append(out, byte(z64enmap[v1]))
	}
	return out
}
func zdeb64(v z) (out z) { //bytes base64 decode;
	diff := d(8 - ((len(v)-1)*6)%8)
	//wpr("base64 decode diff",diff,"len(v)",len(v), v, string(v))
	if diff > 6 {
		ppr("base64 value error")
		return nil
	}
	n := ((led(v)-1)*6 + diff) / 8
	out = make(z, n)
	var outst, outed int64
	vi := 0
	for i := d0; i < led(out)*8; {
		outst = i
		outed = i + 6
		if i == 0 {
			outed = diff
			i += diff
		} else {
			i += 6
		}
		//wpr("decode base64","n",n,"i",i,"vi",vi,"outst",outst,"outed",outed,"diff",diff,"v[vi]", v[vi])
		switch v[vi] {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			//wpr("decode base64 val",d(v[vi])-'0')
			zputd(out, outst, outed, d(v[vi])-'0')
		case 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z':
			//wpr("decode base64 val",10+d(v[vi])-'a')
			zputd(out, outst, outed, 10+d(v[vi])-'a')
		case 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z':
			//wpr("decode base64 val",36+d(v[vi])-'A')
			zputd(out, outst, outed, 36+d(v[vi])-'A')
		case '_':
			//wpr("decode base64 val",62)
			zputd(out, outst, outed, 62)
		case '.':
			//wpr("decode base64 val",63)
			zputd(out, outst, outed, 63)
		default:
			ppr("decode base64 error", vi, v[vi:])
			return nil
		}
		vi += 1
	}
	//wpr("decode base64 result bytes",out)
	return out
}

func Ib64(i I) z {
	return zenb64(Iz(i))
}
func b64I(v z) I {
	return zI(zdeb64(v))
}
func Ub64(i U) z {
	return zenb64(Uz(i))
}
func b64U(v z) U {
	return zU(zdeb64(v))
}
func db64(i d) z {
	return zenb64(dz(i))
}
func b64d(v z) d {
	return d(binary.BigEndian.Uint64(zdeb64(v)))
}
func d4b64(i d4) z {
	return zenb64(d4z(i))
}
func b64d4(v z) d4 {
	return d4(binary.BigEndian.Uint32(zdeb64(v)))
}
func d2b64(i d2) z {
	return zenb64(d2z(i))
}
func b64d2(v z) d2 {
	return d2(binary.BigEndian.Uint16(zdeb64(v)))
}
func ddb64(i dd) z {
	return zenb64(ddz(i))
}
func b64dd(v z) dd {
	return dd(zdeb64(v)[0])
}
func ub64(i u) z {
	return zenb64(uz(i))
}
func b64u(v z) u {
	return binary.BigEndian.Uint64(zdeb64(v))
}
func u4b64(i u4) z {
	return zenb64(u4z(i))
}
func b64u4(v z) u4 {
	return binary.BigEndian.Uint32(zdeb64(v))
}
func u2b64(i u2) z {
	return zenb64(u2z(i))
}
func b64u2(v z) u2 {
	return binary.BigEndian.Uint16(zdeb64(v))
}
func uub64(i uu) z {
	return zenb64(uuz(i))
}
func b64uu(v z) uu {
	return zdeb64(v)[0]
}

// append many; as best not in one list avoid cover data error;
func am[T any](v []T, as ...any) []T {
	for _, a := range as {
		switch a.(type) {
		case T:
			v = append(v, a.(T))
		case []T:
			v = append(v, a.([]T)...)
		default:
			E("type error:", tn(a), a)
		}
	}
	return v
}

// append many new; as best not in one list avoid cover data error;
func amn[T any](v []T, as ...any) []T {
	l := len(v)
	for _, a := range as {
		switch a.(type) {
		case T:
			l += 1
		case []T:
			l += len(a.([]T))
		default:
			E("type error:", tn(a), a)
		}
	}
	n := make([]T, l)
	n = n[:0]
	n = append(n, v...)
	for _, a := range as {
		switch a.(type) {
		case T:
			n = append(n, a.(T))
		case []T:
			n = append(n, a.([]T)...)
		default:
			E("type error:", tn(a), a)
		}
	}
	return n
}

// bytes append many; as best not in one list avoid cover data error;
func zam(v []byte, as ...any) (ret []byte) {
	for _, a := range as {
		switch a.(type) {
		case byte:
			v = append(v, a.(byte))
		case []byte:
			v = append(v, a.([]byte)...)
		case string:
			v = zam(v, z(a.(string)))
		case rune:
			rn := s([]rune{a.(rune)})
			v = zam(v, z(rn))
		case int8:
			v = zam(v, byte(a.(int8)))
		case int16:
			v = zam(v, byte(a.(int16)>>8), byte(a.(int16)>>0))
		case int64:
			v = zam(v, byte(a.(int16)>>56), byte(a.(int16)>>48), byte(a.(int16)>>40), byte(a.(int16)>>32), byte(a.(int16)>>24), byte(a.(int16)>>16), byte(a.(int16)>>8), byte(a.(int16)>>0))
		case uint16:
			v = zam(v, byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		case uint32:
			v = zam(v, byte(a.(uint32)>>24), byte(a.(uint32)>>16), byte(a.(uint32)>>8), byte(a.(uint32)>>0))
		case uint64:
			v = zam(v, byte(a.(uint64)>>56), byte(a.(uint64)>>48), byte(a.(uint64)>>40), byte(a.(uint64)>>32), byte(a.(uint64)>>24), byte(a.(uint64)>>16), byte(a.(uint64)>>8), byte(a.(uint64)>>0))
		case bool:
			if a.(bool) {
				v = append(v, 1)
			} else {
				v = append(v, 0)
			}
		case float32:
			u4 := math.Float32bits(a.(float32))
			v = zam(v, byte(u4>>24), byte(u4>>16), byte(u4>>8), byte(u4>>0))
		case float64:
			u8 := math.Float64bits(a.(float64))
			v = zam(v, byte(u8>>56), byte(u8>>48), byte(u8>>40), byte(u8>>32), byte(u8>>24), byte(u8>>16), byte(u8>>8), byte(u8>>0))
		default:
			E("type error:", tn(a), a)
		}
	}
	return v
}

// quick sequence
type sequence[T any] struct {
	It []T
}

// new sequence;
func new_sequence[T any]() *sequence[T] {
	qs := &sequence[T]{}
	return qs
}

// new sequence values
func new_sequencev[T any](values ...T) *sequence[T] {
	qs := &sequence[T]{It: values}
	return qs
}

// unique insert
func (qs *sequence[T]) Insert(cmpf func(a T, b T) int, values ...T) (oqs *sequence[T]) {
	for _, value := range values {
		if len(qs.It) == 0 {
			qs.It = []T{value}
			continue
		}
		start := 0
		end := len(qs.It) - 1
		cur := end / 2
		for true {
			cmpr := cmpf(value, qs.It[cur])
			if cmpr < 0 {
				end = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2-1 >= start {
						cur = cur2 - 1
						end = cur
					} else {
						qs.It = append(qs.It[:cur*1+1], qs.It[cur*1:]...)
						qs.It[cur*1] = value
						goto insend
					}
				} else {
					cur = cur2
				}
			} else if cmpr > 0 {
				start = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2+1 <= end {
						cur = cur2 + 1
						start = cur
					} else {
						if (cur+1)*1+1 <= len(qs.It) {
							qs.It = append(qs.It[:(cur+1)*1+1], qs.It[(cur+1)*1:]...)
							qs.It[(cur+1)*1] = value
						} else {
							qs.It = append(qs.It, value)
						}
						goto insend
					}
				} else {
					cur = cur2
				}
			} else {
				goto insend
			}
		}
	insend:
	}
	return qs
}

func (qs *sequence[T]) Remove(cmpf func(a T, b T) int, values ...T) (oqs *sequence[T]) {
	for _, value := range values {
		if len(qs.It) == 0 {
			break
		}
		start := 0
		end := len(qs.It) - 1
		cur := end / 2
		for cur < len(qs.It) {
			cmpr := cmpf(value, qs.It[cur])
			if cmpr < 0 {
				end = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2-1 >= start {
						cur = cur2 - 1
						end = cur
					} else {
						goto rmend
					}
				} else {
					cur = cur2
				}
			} else if cmpr > 0 {
				start = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2+1 <= end {
						cur = cur2 + 1
						start = cur
					} else {
						goto rmend
					}
				} else {
					cur = cur2
				}
			} else {
				qs.It = append(qs.It[:cur], qs.It[cur+1:]...)
				goto rmend
			}
		}
	rmend:
	}
	return qs
}

func (qs *sequence[T]) Index(cmpf func(a T, b T) int, value T) (index int) {
	index = -1
	start := 0
	end := len(qs.It) - 1
	cur := end / 2
	for cur < len(qs.It) {
		cmpr := cmpf(value, qs.It[cur])
		if cmpr < 0 {
			end = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2-1 >= start {
					cur = cur2 - 1
					end = cur
				} else {
					return -1
				}
			} else {
				cur = cur2
			}
		} else if cmpr > 0 {
			start = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2+1 <= end {
					cur = cur2 + 1
					start = cur
				} else {
					return -1
				}
			} else {
				cur = cur2
			}
		} else {
			return cur
		}
	}
	return index
}

func (qs *sequence[T]) IndexFloor(cmpf func(a T, b T) int, value T) (index int, beq bool) {
	index = -1
	start := 0
	end := len(qs.It) - 1
	cur := end / 2
	for cur < len(qs.It) {
		cmpr := cmpf(value, qs.It[cur])
		if cmpr < 0 {
			end = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2-1 >= start {
					cur = cur2 - 1
					end = cur
				} else {
					return cur - 1, false
				}
			} else {
				cur = cur2
			}
		} else if cmpr > 0 {
			start = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2+1 <= end {
					cur = cur2 + 1
					start = cur
				} else {
					return cur, false
				}
			} else {
				cur = cur2
			}
		} else {
			return cur, true
		}
	}
	return index, beq
}

func (qs *sequence[T]) IndexCeiling(cmpf func(a T, b T) int, value T) (index int, beq bool) {
	index = -1
	start := 0
	end := len(qs.It) - 1
	cur := end / 2
	for cur < len(qs.It) {
		cmpr := cmpf(value, qs.It[cur])
		if cmpr < 0 {
			end = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2-1 >= start {
					cur = cur2 - 1
					end = cur
				} else {
					return cur, false
				}
			} else {
				cur = cur2
			}
		} else if cmpr > 0 {
			start = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2+1 <= end {
					cur = cur2 + 1
					start = cur
				} else {
					return cur + 1, false
				}
			} else {
				cur = cur2
			}
		} else {
			return cur, true
		}
	}
	return index, beq
}

func (qs *sequence[T]) Clear() {
	if qs != nil {
		qs.It = nil
	}
}

//rune unicode umap unicode char map key value;

type umap[V any] struct { //实测在intel10代CPU i9-10885H 1400万百度条目插入又读取用时20秒速度70万一秒, 只插入用时11秒127.3万一秒,全部列举计数用时0.57秒;
	Root *sequence[*umitem[V]]
}

type umitem[V any] struct {
	ek []rune
	v  V
	bv bool
	i  *sequence[*umitem[V]]
}

func umitemfirstcmp[V any](a, b *umitem[V]) int {
	return umfirstcmp(a.ek, b.ek)
}

// string same count
func umsamecnt(a, b []rune) (nsame int) {
	le := min(len(a), len(b))
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	return samecnt
}

func umfirstcmp(a, b []rune) int {
	if a[0] < b[0] {
		return -1
	} else if a[0] > b[0] {
		return 1
	} else {
		return 0
	}
}

func umcmp(a, b []rune) int {
	le := min(len(a), len(b))
	if le == 0 {
		E("比较参数错误")
	}
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	if samecnt == le {
		if len(a) > len(b) {
			return 1
		} else if len(a) < len(b) {
			return -1
		} else {
			return 0
		}
	} else {
		if a[samecnt] < b[samecnt] {
			return -1
		} else if a[samecnt] > b[samecnt] {
			return 1
		} else {
			E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
		}
	}
	E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
	return 0
}

func umclone(us []rune) []rune {
	nus := make([]rune, len(us))
	copy(nus, us)
	return nus
}

func newumap[V any]() *umap[V] {
	w := &umap[V]{}
	w.Root = new_sequence[*umitem[V]]()
	return w
}

func (w *umap[V]) Put(kb []rune, val V) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			cur.Insert(umitemfirstcmp, &umitem[V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = new_sequencev(&umitem[V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &umitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = new_sequencev(on)
					return nil
				} else if sn < len(ke) {
					on := &umitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &umitem[V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if umcmp(on.ek, nn.ek) < 0 {
						cur.It[i].i = new_sequencev(on, nn)
					} else {
						cur.It[i].i = new_sequencev(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

func (w *umap[V]) MustGet(key []rune) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *umap[V]) Get(kb []rune) (val V, er error) {
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *umap[V]) Del(kb []rune) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(umitemfirstcmp, cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *umap[V]) Exist(kb []rune) bool {
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *umap[V]) Floor(kb []rune) *umiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*umiterp[V]
	for true {
		i, beq := cur.IndexFloor(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &umiterp[V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return newumiter[V](w, ip, cur.It[i].bv)
				} else {
					it := newumiter[V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &umiterp[V]{qs: cur, i: i})
							it := newumiter[V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return newumiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return newumiter[V](w, ip, false)
			}
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &umiterp[V]{qs: cur, i: i})
					return newumiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &umiterp[V]{qs: cur, i: i})
							return newumiter[V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if umsamecnt(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return newumiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := newumiter[V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						return newumiter[V](w, ip, false)
					}
				} else {
					ip = append(ip, &umiterp[V]{qs: cur, i: i})
					it := newumiter[V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *umap[V]) Ceiling(key []rune) *umiter[V] {
	kb := key
	cur := w.Root
	ke := kb
	var ip []*umiterp[V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &umiterp[V]{qs: w.Root, i: 0})
			return newumiter[V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &umiterp[V]{qs: cur, i: i})
				return newumiter[V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &umiterp[V]{qs: cur, i: i})
					return newumiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &umiterp[V]{qs: cur, i: i})
							return newumiter[V](w, ip, false)
						}
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *umap[V]) Prematch(kb []rune) *umpiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*umiterp[V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &umiterp[V]{qs: cur, i: i})
					ke = ke[sn:]
					return newumpiter[V](w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *umap[V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *umap[V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(u)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(u))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func (w *umap[V]) Keys() (ks []string) {
	var k []rune
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, string(it.Key()))
	}
	return ks
}

func (w *umap[V]) Range(itf func(k []rune) bool) {
	var k []rune
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *umap[V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *umap[V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *umap[V]) dirIter(dir *sequence[*umitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, z(s(dir.It[i].ek))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *umap[V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *sequence[*umitem[V]]) error
		getqs = func(qs *sequence[*umitem[V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *sequence[*umitem[V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = new_sequence[*umitem[V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &umitem[V]{ek: []rune(s(ek)), v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *umap[V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *umap[V]) dirIter2(dir *sequence[*umitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, z(s(dir.It[i].ek))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *umap[V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *sequence[*umitem[V]]) error
	getqs = func(qs *sequence[*umitem[V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *sequence[*umitem[V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = new_sequence[*umitem[V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &umitem[V]{ek: []rune(s(ek)), v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

func (w *umap[V]) Count() (n int) {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		n += 1
	}
	return n
}

func (w *umap[V]) Print() {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		ipr(s(it.Key()), it.Val())
	}
}

type umiterp[V any] struct {
	qs *sequence[*umitem[V]]
	i  int
}

type umiter[V any] struct {
	w      *umap[V]
	ip     []*umiterp[V]
	firstv bool
}

func newumiter[V any](w *umap[V], ip []*umiterp[V], firstv bool) *umiter[V] {
	ir := &umiter[V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *umiter[V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *umiter[V]) Key() (k []rune) {
	kb := []rune{}
	for _, i := range ir.ip {
		kb = append(kb, i.qs.It[i.i].ek...)
	}
	return kb
}

func (ir *umiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *umiter[V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &umiterp[V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &umiterp[V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *umiter[V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &umiterp[V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *umiter[V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &umiterp[V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

type umpiter[V any] struct {
	w  *umap[V]
	ip []*umiterp[V]
	ke []rune
	bf bool
}

func newumpiter[V any](w *umap[V], ke []rune, ip []*umiterp[V]) *umpiter[V] {
	ir := &umpiter[V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *umpiter[V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *umpiter[V]) Key() (k []rune) {
	kb := []rune{}
	for _, i := range ir.ip {
		kb = append(kb, []rune(i.qs.It[i.i].ek)...)
	}
	return kb
}

func (ir *umpiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *umpiter[V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(umitemfirstcmp[V], &umitem[V]{ek: []rune{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := umsamecnt(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &umiterp[V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &umiterp[V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

//end of umap define

//u16map unicode char map key value;

type u16map[V any] struct { //实测在intel10代CPU i9-10885H 1400万百度条目插入又读取用时20秒速度70万一秒, 只插入用时11秒127.3万一秒,全部列举计数用时0.57秒;
	Root *sequence[*u16mitem[V]]
}

type u16mitem[V any] struct {
	ek []uint16
	v  V
	bv bool
	i  *sequence[*u16mitem[V]]
}

func u16mitemfirstcmp[V any](a, b *u16mitem[V]) int {
	return u16mfirstcmp(a.ek, b.ek)
}

// string same count
func u16msamecnt(a, b []uint16) (nsame int) {
	le := min(len(a), len(b))
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	return samecnt
}

func u16mfirstcmp(a, b []uint16) int {
	if a[0] < b[0] {
		return -1
	} else if a[0] > b[0] {
		return 1
	} else {
		return 0
	}
}

func u16mcmp(a, b []uint16) int {
	le := min(len(a), len(b))
	if le == 0 {
		E("比较参数错误")
	}
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	if samecnt == le {
		if len(a) > len(b) {
			return 1
		} else if len(a) < len(b) {
			return -1
		} else {
			return 0
		}
	} else {
		if a[samecnt] < b[samecnt] {
			return -1
		} else if a[samecnt] > b[samecnt] {
			return 1
		} else {
			E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
		}
	}
	E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
	return 0
}

func u16mclone(us []uint16) []uint16 {
	nus := make([]uint16, len(us))
	copy(nus, us)
	return nus
}

func u16mapnew[V any]() *u16map[V] {
	w := &u16map[V]{}
	w.Root = new_sequence[*u16mitem[V]]()
	return w
}

func (w *u16map[V]) Put(kb []uint16, val V) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			cur.Insert(u16mitemfirstcmp, &u16mitem[V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = new_sequencev(&u16mitem[V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &u16mitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = new_sequencev(on)
					return nil
				} else if sn < len(ke) {
					on := &u16mitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &u16mitem[V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if u16mcmp(on.ek, nn.ek) < 0 {
						cur.It[i].i = new_sequencev(on, nn)
					} else {
						cur.It[i].i = new_sequencev(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

func (w *u16map[V]) MustGet(key []uint16) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *u16map[V]) Get(kb []uint16) (val V, er error) {
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *u16map[V]) Del(kb []uint16) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(u16mitemfirstcmp, cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *u16map[V]) Exist(kb []uint16) bool {
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *u16map[V]) Floor(kb []uint16) *u16miter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*u16miterp[V]
	for true {
		i, beq := cur.IndexFloor(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &u16miterp[V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return newu16miter[V](w, ip, cur.It[i].bv)
				} else {
					it := newu16miter[V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &u16miterp[V]{qs: cur, i: i})
							it := newu16miter[V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return newu16miter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return newu16miter[V](w, ip, false)
			}
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &u16miterp[V]{qs: cur, i: i})
					return newu16miter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &u16miterp[V]{qs: cur, i: i})
							return newu16miter[V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if u16msamecnt(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return newu16miter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := newu16miter[V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						return newu16miter[V](w, ip, false)
					}
				} else {
					ip = append(ip, &u16miterp[V]{qs: cur, i: i})
					it := newu16miter[V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *u16map[V]) Ceiling(key []uint16) *u16miter[V] {
	kb := key
	cur := w.Root
	ke := kb
	var ip []*u16miterp[V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &u16miterp[V]{qs: w.Root, i: 0})
			return newu16miter[V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &u16miterp[V]{qs: cur, i: i})
				return newu16miter[V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &u16miterp[V]{qs: cur, i: i})
					return newu16miter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &u16miterp[V]{qs: cur, i: i})
							return newu16miter[V](w, ip, false)
						}
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *u16map[V]) Prematch(kb []uint16) *u16mpiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*u16miterp[V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &u16miterp[V]{qs: cur, i: i})
					ke = ke[sn:]
					return newu16mpiter[V](w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *u16map[V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *u16map[V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(u)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(u))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func (w *u16map[V]) Keys() (ks []string) {
	var k []uint16
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, string(utf16.Decode(it.Key())))
	}
	return ks
}

func (w *u16map[V]) Range(itf func(k []uint16) bool) {
	var k []uint16
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *u16map[V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *u16map[V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *u16map[V]) dirIter(dir *sequence[*u16mitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, z(s(utf16.Decode(dir.It[i].ek)))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *u16map[V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *sequence[*u16mitem[V]]) error
		getqs = func(qs *sequence[*u16mitem[V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *sequence[*u16mitem[V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = new_sequence[*u16mitem[V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &u16mitem[V]{ek: utf16.Encode([]rune(s(ek))), v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *u16map[V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *u16map[V]) dirIter2(dir *sequence[*u16mitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, z(s(utf16.Decode(dir.It[i].ek)))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *u16map[V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *sequence[*u16mitem[V]]) error
	getqs = func(qs *sequence[*u16mitem[V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *sequence[*u16mitem[V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = new_sequence[*u16mitem[V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &u16mitem[V]{ek: utf16.Encode([]rune(s(ek))), v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

func (w *u16map[V]) Count() (n int) {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		n += 1
	}
	return n
}

func (w *u16map[V]) Print() {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		ipr(string(utf16.Decode(it.Key())), it.Val())
	}
}

type u16miterp[V any] struct {
	qs *sequence[*u16mitem[V]]
	i  int
}

type u16miter[V any] struct {
	w      *u16map[V]
	ip     []*u16miterp[V]
	firstv bool
}

func newu16miter[V any](w *u16map[V], ip []*u16miterp[V], firstv bool) *u16miter[V] {
	ir := &u16miter[V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *u16miter[V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *u16miter[V]) Key() (k []uint16) {
	kb := []uint16{}
	for _, i := range ir.ip {
		kb = append(kb, i.qs.It[i.i].ek...)
	}
	return kb
}

func (ir *u16miter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *u16miter[V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &u16miterp[V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &u16miterp[V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *u16miter[V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &u16miterp[V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *u16miter[V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &u16miterp[V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

type u16mpiter[V any] struct {
	w  *u16map[V]
	ip []*u16miterp[V]
	ke []uint16
	bf bool
}

func newu16mpiter[V any](w *u16map[V], ke []uint16, ip []*u16miterp[V]) *u16mpiter[V] {
	ir := &u16mpiter[V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *u16mpiter[V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *u16mpiter[V]) Key() (k []uint16) {
	kb := []uint16{}
	for _, i := range ir.ip {
		kb = append(kb, []uint16(i.qs.It[i.i].ek)...)
	}
	return kb
}

func (ir *u16mpiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *u16mpiter[V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(u16mitemfirstcmp[V], &u16mitem[V]{ek: []uint16{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := u16msamecnt(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &u16miterp[V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &u16miterp[V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

//end of u16map define

//bytemap unicode char map key value;

type bytemap[V any] struct { //实测在intel10代CPU i9-10885H 1400万百度条目插入又读取用时20秒速度70万一秒, 只插入用时11秒127.3万一秒,全部列举计数用时0.57秒;
	Root *sequence[*bytemitem[V]]
}

type bytemitem[V any] struct {
	ek []byte
	v  V
	bv bool
	i  *sequence[*bytemitem[V]]
}

func bytemitemfirstcmp[V any](a, b *bytemitem[V]) int {
	return bytemfirstcmp(a.ek, b.ek)
}

// string same count
func bytemsamecnt(a, b []byte) (nsame int) {
	le := min(len(a), len(b))
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	return samecnt
}

func bytemfirstcmp(a, b []byte) int {
	if a[0] < b[0] {
		return -1
	} else if a[0] > b[0] {
		return 1
	} else {
		return 0
	}
}

func bytemcmp(a, b []byte) int {
	le := min(len(a), len(b))
	if le == 0 {
		E("比较参数错误")
	}
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	if samecnt == le {
		if len(a) > len(b) {
			return 1
		} else if len(a) < len(b) {
			return -1
		} else {
			return 0
		}
	} else {
		if a[samecnt] < b[samecnt] {
			return -1
		} else if a[samecnt] > b[samecnt] {
			return 1
		} else {
			E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
		}
	}
	E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
	return 0
}

func bytemclone(us []byte) []byte {
	nus := make([]byte, len(us))
	copy(nus, us)
	return nus
}

func newbytemap[V any]() *bytemap[V] {
	w := &bytemap[V]{}
	w.Root = new_sequence[*bytemitem[V]]()
	return w
}

func (w *bytemap[V]) Put(kb []byte, val V) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			cur.Insert(bytemitemfirstcmp, &bytemitem[V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = new_sequencev(&bytemitem[V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &bytemitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = new_sequencev(on)
					return nil
				} else if sn < len(ke) {
					on := &bytemitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &bytemitem[V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if bytemcmp(on.ek, nn.ek) < 0 {
						cur.It[i].i = new_sequencev(on, nn)
					} else {
						cur.It[i].i = new_sequencev(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

func (w *bytemap[V]) MustGet(key []byte) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *bytemap[V]) Get(kb []byte) (val V, er error) {
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *bytemap[V]) Del(kb []byte) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(bytemitemfirstcmp, cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *bytemap[V]) Exist(kb []byte) bool {
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *bytemap[V]) Floor(kb []byte) *bytemiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*bytemiterp[V]
	for true {
		i, beq := cur.IndexFloor(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return newbytemiter[V](w, ip, cur.It[i].bv)
				} else {
					it := newbytemiter[V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
							it := newbytemiter[V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return newbytemiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return newbytemiter[V](w, ip, false)
			}
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
					return newbytemiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
							return newbytemiter[V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if bytemsamecnt(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return newbytemiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := newbytemiter[V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						return newbytemiter[V](w, ip, false)
					}
				} else {
					ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
					it := newbytemiter[V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *bytemap[V]) Ceiling(key []byte) *bytemiter[V] {
	kb := key
	cur := w.Root
	ke := kb
	var ip []*bytemiterp[V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &bytemiterp[V]{qs: w.Root, i: 0})
			return newbytemiter[V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
				return newbytemiter[V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
					return newbytemiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
							return newbytemiter[V](w, ip, false)
						}
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *bytemap[V]) Prematch(kb []byte) *bytempiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*bytemiterp[V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
					ke = ke[sn:]
					return newbytempiter[V](w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *bytemap[V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *bytemap[V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "byte":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(u)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(u))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func (w *bytemap[V]) Keys() (ks []string) {
	var k []byte
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, string(it.Key()))
	}
	return ks
}

func (w *bytemap[V]) Range(itf func(k []byte) bool) {
	var k []byte
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *bytemap[V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *bytemap[V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *bytemap[V]) dirIter(dir *sequence[*bytemitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, dir.It[i].ek...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *bytemap[V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *sequence[*bytemitem[V]]) error
		getqs = func(qs *sequence[*bytemitem[V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *sequence[*bytemitem[V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = new_sequence[*bytemitem[V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &bytemitem[V]{ek: ek, v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *bytemap[V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *bytemap[V]) dirIter2(dir *sequence[*bytemitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, dir.It[i].ek...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *bytemap[V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *sequence[*bytemitem[V]]) error
	getqs = func(qs *sequence[*bytemitem[V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *sequence[*bytemitem[V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = new_sequence[*bytemitem[V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &bytemitem[V]{ek: ek, v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

func (w *bytemap[V]) Count() (n int) {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		n += 1
	}
	return n
}

func (w *bytemap[V]) Print() {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		ipr(string(it.Key()), it.Val())
	}
}

type bytemiterp[V any] struct {
	qs *sequence[*bytemitem[V]]
	i  int
}

type bytemiter[V any] struct {
	w      *bytemap[V]
	ip     []*bytemiterp[V]
	firstv bool
}

func newbytemiter[V any](w *bytemap[V], ip []*bytemiterp[V], firstv bool) *bytemiter[V] {
	ir := &bytemiter[V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *bytemiter[V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *bytemiter[V]) Key() (k []byte) {
	kb := []byte{}
	for _, i := range ir.ip {
		kb = append(kb, i.qs.It[i.i].ek...)
	}
	return kb
}

func (ir *bytemiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *bytemiter[V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &bytemiterp[V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &bytemiterp[V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *bytemiter[V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &bytemiterp[V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *bytemiter[V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &bytemiterp[V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

type bytempiter[V any] struct {
	w  *bytemap[V]
	ip []*bytemiterp[V]
	ke []byte
	bf bool
}

func newbytempiter[V any](w *bytemap[V], ke []byte, ip []*bytemiterp[V]) *bytempiter[V] {
	ir := &bytempiter[V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *bytempiter[V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *bytempiter[V]) Key() (k []byte) {
	kb := []byte{}
	for _, i := range ir.ip {
		kb = append(kb, []byte(i.qs.It[i.i].ek)...)
	}
	return kb
}

func (ir *bytempiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *bytempiter[V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(bytemitemfirstcmp[V], &bytemitem[V]{ek: []byte{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := bytemsamecnt(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &bytemiterp[V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &bytemiterp[V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

//end of bytemap define

//string item smap unicode char map key value;

type smap[V any] struct { //实测在intel10代CPU i9-10885H 1400万百度条目插入又读取用时20秒速度70万一秒, 只插入用时11秒127.3万一秒,全部列举计数用时0.57秒;
	Root *sequence[*smitem[V]]
}

type smitem[V any] struct {
	ek []string
	v  V
	bv bool
	i  *sequence[*smitem[V]]
}

func smitemfirstcmp[V any](a, b *smitem[V]) int {
	return smfirstcmp(a.ek, b.ek)
}

// string same count
func smsamecnt(a, b []string) (nsame int) {
	le := min(len(a), len(b))
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	return samecnt
}

func smfirstcmp(a, b []string) int {
	if a[0] < b[0] {
		return -1
	} else if a[0] > b[0] {
		return 1
	} else {
		return 0
	}
}

func smcmp(a, b []string) int {
	le := min(len(a), len(b))
	if le == 0 {
		E("比较参数错误")
	}
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	if samecnt == le {
		if len(a) > len(b) {
			return 1
		} else if len(a) < len(b) {
			return -1
		} else {
			return 0
		}
	} else {
		if a[samecnt] < b[samecnt] {
			return -1
		} else if a[samecnt] > b[samecnt] {
			return 1
		} else {
			E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
		}
	}
	E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
	return 0
}

func smclone(us []string) []string {
	nus := make([]string, len(us))
	for i, v := range us {
		nus[i] = v
	}
	return nus
}

func newsmap[V any]() *smap[V] {
	w := &smap[V]{}
	w.Root = new_sequence[*smitem[V]]()
	return w
}

func (w *smap[V]) Put(kb []string, val V) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			cur.Insert(smitemfirstcmp, &smitem[V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = new_sequencev(&smitem[V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &smitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = new_sequencev(on)
					return nil
				} else if sn < len(ke) {
					on := &smitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &smitem[V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if smcmp(on.ek, nn.ek) < 0 {
						cur.It[i].i = new_sequencev(on, nn)
					} else {
						cur.It[i].i = new_sequencev(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

func (w *smap[V]) MustGet(key []string) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *smap[V]) Get(kb []string) (val V, er error) {
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *smap[V]) Del(kb []string) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(smitemfirstcmp, cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *smap[V]) Exist(kb []string) bool {
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *smap[V]) Floor(kb []string) *smiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*smiterp[V]
	for true {
		i, beq := cur.IndexFloor(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &smiterp[V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return newsmiter[V](w, ip, cur.It[i].bv)
				} else {
					it := newsmiter[V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &smiterp[V]{qs: cur, i: i})
							it := newsmiter[V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return newsmiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return newsmiter[V](w, ip, false)
			}
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &smiterp[V]{qs: cur, i: i})
					return newsmiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &smiterp[V]{qs: cur, i: i})
							return newsmiter[V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if smsamecnt(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return newsmiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := newsmiter[V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						return newsmiter[V](w, ip, false)
					}
				} else {
					ip = append(ip, &smiterp[V]{qs: cur, i: i})
					it := newsmiter[V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *smap[V]) Ceiling(key []string) *smiter[V] {
	kb := key
	cur := w.Root
	ke := kb
	var ip []*smiterp[V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &smiterp[V]{qs: w.Root, i: 0})
			return newsmiter[V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &smiterp[V]{qs: cur, i: i})
				return newsmiter[V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &smiterp[V]{qs: cur, i: i})
					return newsmiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &smiterp[V]{qs: cur, i: i})
							return newsmiter[V](w, ip, false)
						}
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *smap[V]) Prematch(kb []string) *smpiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*smiterp[V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &smiterp[V]{qs: cur, i: i})
					ke = ke[sn:]
					return newsmpiter[V](w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *smap[V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *smap[V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		} else if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint16":
		if len(b) == 2 {
			u := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(u))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(u))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			u := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(u)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			u := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(u))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func (w *smap[V]) Keys() (ks [][]string) {
	var k []string
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, it.Key())
	}
	return ks
}

func (w *smap[V]) Range(itf func(k []string) bool) {
	var k []string
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *smap[V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *smap[V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *smap[V]) dirIter(dir *sequence[*smitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, z(sjoin(dir.It[i].ek, "\t"))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *smap[V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *sequence[*smitem[V]]) error
		getqs = func(qs *sequence[*smitem[V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *sequence[*smitem[V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = new_sequence[*smitem[V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &smitem[V]{ek: ssp(s(ek), "\t"), v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *smap[V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *smap[V]) dirIter2(dir *sequence[*smitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, z(sjoin(dir.It[i].ek, "\t"))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *smap[V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *sequence[*smitem[V]]) error
	getqs = func(qs *sequence[*smitem[V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *sequence[*smitem[V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = new_sequence[*smitem[V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &smitem[V]{ek: ssp(s(ek), "\t"), v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

func (w *smap[V]) Count() (n int) {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		n += 1
	}
	return n
}

func (w *smap[V]) Print() {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		pr(it.Key(), it.Val())
	}
}

type smiterp[V any] struct {
	qs *sequence[*smitem[V]]
	i  int
}

type smiter[V any] struct {
	w      *smap[V]
	ip     []*smiterp[V]
	firstv bool
}

func newsmiter[V any](w *smap[V], ip []*smiterp[V], firstv bool) *smiter[V] {
	ir := &smiter[V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *smiter[V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *smiter[V]) Key() (k []string) {
	kb := []string{}
	for _, i := range ir.ip {
		kb = append(kb, i.qs.It[i.i].ek...)
	}
	return kb
}

func (ir *smiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *smiter[V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &smiterp[V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &smiterp[V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *smiter[V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &smiterp[V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *smiter[V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &smiterp[V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

type smpiter[V any] struct {
	w  *smap[V]
	ip []*smiterp[V]
	ke []string
	bf bool
}

func newsmpiter[V any](w *smap[V], ke []string, ip []*smiterp[V]) *smpiter[V] {
	ir := &smpiter[V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *smpiter[V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *smpiter[V]) Key() (k []string) {
	kb := []string{}
	for _, i := range ir.ip {
		kb = append(kb, []string(i.qs.It[i.i].ek)...)
	}
	return kb
}

func (ir *smpiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *smpiter[V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(smitemfirstcmp[V], &smitem[V]{ek: []string{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := smsamecnt(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &smiterp[V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &smiterp[V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

//end of smap define

// read stdin multiple lines;
func StdinReadLineList() (lines []string) {
	var binblock, binb2 bool
	scanner := bufio.NewScanner(os.Stdin)
	prefix := ""
	for scanner.Scan() {
		st := scanner.Text()
		//fmt.Println(st)
		if binblock == false && strings.Trim(st, " \r\n\t") == "" {
			break
		}
		if binblock {
			lines[len(lines)-1] += st
		} else if binb2 {
			lines[len(lines)-1] += st
		} else {
			lines = append(lines, st)
		}

		for i := 0; i < len(st); i++ {
			if binb2 == false {
				if binblock == false && st[i] == '"' {
					binblock = true
				} else if st[i] == '\\' {
					i += 1
				} else if binblock == true && st[i] == '"' {
					binblock = false
				}
			}
			if binblock == false {
				if binb2 == false && st[i] == '`' {
					binb2 = true
				} else if st[i] == '\\' {
					i += 1
				} else if binb2 == true && st[i] == '`' {
					binb2 = false
				}
			}
		}
		prefix = ""
		for i := 0; i < len(st); i += 1 {
			if st[i] == '\t' {
				prefix += "\t"
			}
		}
		//前面空格或者Tab自动填充
		//robotgo.TypeStr(prefix)

	}
	return lines
}

// read stdin multiple lines;
func StdinReadLines() (linesstr string) {
	var lines []string
	var binblock, binb2 bool
	scanner := bufio.NewScanner(os.Stdin)
	prefix := ""
	for scanner.Scan() {
		st := scanner.Text()
		//fmt.Println(st)
		if binblock == false && strings.Trim(st, " \r\n\t") == "" {
			break
		}
		if binblock {
			lines[len(lines)-1] += st
		} else if binb2 {
			lines[len(lines)-1] += st
		} else {
			lines = append(lines, st)
		}

		for i := 0; i < len(st); i++ {
			if binb2 == false {
				if binblock == false && st[i] == '"' {
					binblock = true
				} else if st[i] == '\\' {
					i += 1
				} else if binblock == true && st[i] == '"' {
					binblock = false
				}
			}
			if binblock == false {
				if binb2 == false && st[i] == '`' {
					binb2 = true
				} else if st[i] == '\\' {
					i += 1
				} else if binb2 == true && st[i] == '`' {
					binb2 = false
				}
			}
		}
		prefix = ""
		for i := 0; i < len(st); i += 1 {
			if st[i] == '\t' {
				prefix += "\t"
			}
		}
		//前面空格或者Tab自动填充
		//robotgo.TypeStr(prefix)

	}
	return strings.Join(lines, "\n")
}

// console scan one line;
func StdinReadLine() (line string) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		st := scanner.Text()
		return st
	}
	return line
}

func cnt(v any, f any) (cnt int) {
	var v0 z
	var f0 z
	switch v.(type) {
	case z:
		v0 = v.(z)
	case s:
		v0 = z(v.(s))
	case rune:
		v0 = z(s([]rune{v.(rune)}))
	case byte:
		v0 = []byte{v.(byte)}
	default:
		E("type error", tn(v), v)
	}
	switch f.(type) {
	case z:
		f0 = f.(z)
	case s:
		f0 = z(f.(s))
	case rune:
		f0 = z(s([]rune{f.(rune)}))
	case byte:
		f0 = []byte{f.(byte)}
	default:
		E("type error", tn(f), f)
	}

	fi := 0
	if len(f0) > 0 {
		for i := 0; i < len(v0); i += 1 {
			if v0[i] == f0[fi] {
				fi += 1
				if fi == len(f0) {
					cnt += 1
					fi = 0
				}
			}
		}
	}
	return cnt
}

// string has sub string
func has(v any, f any) (cnt bool) {
	var v0 z
	var f0 z
	switch v.(type) {
	case z:
		v0 = v.(z)
	case s:
		v0 = z(v.(s))
	case rune:
		v0 = z(s([]rune{v.(rune)}))
	case byte:
		v0 = []byte{v.(byte)}
	default:
		E("type error", tn(v), v)
	}
	switch f.(type) {
	case z:
		f0 = f.(z)
	case s:
		f0 = z(f.(s))
	case rune:
		f0 = z(s([]rune{f.(rune)}))
	case byte:
		f0 = []byte{f.(byte)}
	default:
		E("type error", tn(f), f)
	}

	fi := 0
	if len(f0) > 0 {
		for i := 0; i < len(v0); i += 1 {
			switch absI(I(v0[i]) - I(f0[fi])) {
			case 0, 32:
				fi += 1
				if fi == len(f0) {
					return true
				}
			default:
				fi = 0
			}
		}
	}
	return false
}

// string or bytes prefix char or bytes or string count;
func pc(v any, f any) (cnt int) {
	var v0 z
	var f0 z
	switch v.(type) {
	case z:
		v0 = v.(z)
	case s:
		v0 = z(v.(s))
	case rune:
		v0 = z(s([]rune{v.(rune)}))
	case byte:
		v0 = []byte{v.(byte)}
	default:
		E("type error", tn(v), v)
	}
	switch f.(type) {
	case z:
		f0 = f.(z)
	case s:
		f0 = z(f.(s))
	case rune:
		f0 = z(s([]rune{f.(rune)}))
	case byte:
		f0 = []byte{f.(byte)}
	default:
		E("type error", tn(f), f)
	}

	fi := 0
	if len(f0) > 0 {
		for i := 0; i < len(v0); i += 1 {
			switch absI(I(v0[i]) - I(f0[fi])) {
			case 0, 32:
				fi += 1
				if fi == len(f0) {
					cnt += 1
					fi = 0
				}
			default:
				return cnt
			}
		}
	}
	return cnt
}

// ternary
func ty[T any](b bool, t, f T) T {
	if b {
		return t
	} else {
		return f
	}
}

func repeat(a any, n int) (o []byte) {
	switch a.(type) {
	case byte:
		for i := 0; i < n; i += 1 {
			o = append(o, a.(byte))
		}
	case rune:
		rn := []rune{}
		for i := 0; i < n; i += 1 {
			rn = append(rn, a.(rune))
		}
		o = append(o, []byte(string(rn))...)
	case string:
		for i := 0; i < n; i += 1 {
			o = append(o, []byte(a.(string))...)
		}
	case []byte:
		for i := 0; i < n; i += 1 {
			o = append(o, a.([]byte)...)
		}
	case uint16:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		}
	case uint32:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(uint16)>>24), byte(a.(uint16)>>16), byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		}
	case uint64:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(uint16)>>56), byte(a.(uint16)>>48), byte(a.(uint16)>>40), byte(a.(uint16)>>32), byte(a.(uint16)>>24), byte(a.(uint16)>>16), byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		}
	case int8:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(int8)>>0))
		}
	case int16:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(int16)>>8), byte(a.(int16)>>0))
		}
	case int64:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(int16)>>56), byte(a.(int16)>>48), byte(a.(int16)>>40), byte(a.(int16)>>32), byte(a.(int16)>>24), byte(a.(int16)>>16), byte(a.(int16)>>8), byte(a.(int16)>>0))
		}
	default:
		panic(reflect.TypeOf(a).String())
	}
	return o
}

// repeat any
func reas(v any, n int) s {
	return s(repeat(v, n))
}

// repeat blank string;
func rebk(n int) s {
	return s(repeat(' ', n))
}

// tab repeat as string;
func retab(n int) s {
	return s(repeat('\t', n))
}

// rebyte with count
func reuu(b byte, cnt int) (out []byte) {
	for i := 0; i < cnt; i += 1 {
		out = append(out, b)
	}
	return out
}

func reru(b rune, cnt int) (out []rune) {
	for i := 0; i < cnt; i += 1 {
		out = append(out, b)
	}
	return out
}

func reruz(b rune, cnt int) (out []byte) {
	rus := []rune{}
	for i := 0; i < cnt; i += 1 {
		rus = append(rus, b)
	}
	return z(s(rus))
}

func rerus(b rune, cnt int) (out s) {
	rus := []rune{}
	for i := 0; i < cnt; i += 1 {
		rus = append(rus, b)
	}
	return s(rus)
}

// repeat newline=nl as string;
func renl(n int) s {
	return s(repeat('\t', n))
}

// repeat any return z
func reaz(v any, n int) z {
	return z(repeat(v, n))
}

/*
type Tree struct {
	name     string
	expr     string //表达式,数据,word phrase sentence typed_data;一般只有一个, 多个expr表示多个条件适用于children, 联系描述;
	note     string
	data     any
	children []*Tree //children;
	parent   *Tree
}

// '//'注解只能在行头,以便快速解析;
func TreeFromBytes(r []byte) (t *Tree, err error) {
	t = &Tree{}
	r = bytes.Trim(r, " \t\r\n")
	if len(r) == 0 {
		return NewTree("", "", nil, nil), nil
	}
	lis := ssp(s(r), "\n")
	oldtabcnt := 0
	curt := t
	curtchain := []*Tree{t}
	for i := 0; i < len(lis); i += 1 {
		tabcnt := pc(lis[i], "\t")
		expr := ""
		note := ""
		dpr("lis[i]", lis[i])
		if len(lis[i]) >= 2 && lis[i][tabcnt] == '/' && lis[i][tabcnt+1] == '/' {
			note = lis[i]
		} else {
			expr = lis[i]
		}
		//跳过""中string的"//"
		// for j := 0; j < len(lis[i]); j += 1 {
		// 	if lis[i][j] == '"' {
		// 		for ; j < len(lis[i]); j += 1 {
		// 			if lis[i][j] == '\\' {
		// 				if lis[i][j+1] == 'x' {
		// 					j += 2
		// 				} else {
		// 					j += 1
		// 				}
		// 			} else if lis[i][j] == '"' {
		// 				j += 1
		// 				break
		// 			}
		// 		}
		// 	} else if j+1 < len(lis[i]) && lis[i][j] == '/' && lis[i][j+1] == '/' {
		// 		expr = trr(s(lis[i][:j]), " \t\r\n")
		// 		note = s(lis[i][j+2:])
		// 		break
		// 	} else {

		// 	}
		// }
		if expr == "" && note == "" {
			if i+1 == len(lis) {
				dpr("continue")
				continue
			}
			expr = lis[i]
		}
		nt := &Tree{expr: expr, note: note}
		if tabcnt == oldtabcnt {
			nt.parent = curt
			curt.children = append(curt.children, nt)
		} else {
			if tabcnt > oldtabcnt {
				if len(curt.children) > 0 {
					curt = curt.children[len(curt.children)-1]
					nt.parent = curt
					curt.children = append(curt.children, nt)
					oldtabcnt = tabcnt
					curtchain = append(curtchain, curt)
				} else {
					oldtabcnt = tabcnt
					nt.parent = curt
					curt.children = append(curt.children, nt)
				}
			} else { //tabcnt < oldtabcnt
				offsetcnt := oldtabcnt - tabcnt
				if offsetcnt >= 1 && offsetcnt <= len(curtchain) {
					curtchain = curtchain[:tabcnt+1]
					curt = curtchain[len(curtchain)-1]
					nt.parent = curt
					curt.children = append(curt.children, nt)
					oldtabcnt = tabcnt
				} else {
					return nil, errors.New("tree document error")
				}
			}
		}
	}
	return t, nil
}

func TreeToBytes(t *Tree) (r []byte) {
	if t == nil {
		return r
	}
	if t.expr == "" && t.note == "" {
		return treeToBytes(t, -1)
	} else {
		return treeToBytes(t, 0)
	}
}

func treeToBytes(t *Tree, deep int) (b []byte) {
	if deep != -1 {
		b = zam(b, repeat('\t', deep), trs(t.expr), ty[s](len(t.note) == 0, "", "\t"), trs(t.note), "\n")
	}
	if len(t.children) == 0 {
		return b
	}
	for _, c := range t.children {
		b = zam(b, treeToBytes(c, deep+1))
	}
	return b
}

type Trees []*Tree

func NewTrees() (o Trees) {
	return Trees([]*Tree{})
}

func (ts Trees) N(na string) (o *Tree) {
	for _, ch := range ts {
		if ch.expr == na {
			return ch
		}
	}
	return o
}

// node by regex
func (ts Trees) R(regex string) (o *Tree) {
	re, ree := regexp.Compile(regex)
	if ree == nil {
		for _, ch := range ts {
			if re.MatchString(ch.expr) {
				return ch
			}
		}
	}
	return o
}

// node parent
func (ts Trees) Parent() (o *Tree) {
	return ts[0].parent
}

// node index
func (ts Trees) I(i int) (o *Tree) {
	return ts[i]
}

// node first
func (ts Trees) First() (o *Tree) {
	return ts[0]
}

// node last
func (ts Trees) Last() (o *Tree) {
	return ts[len(ts)-1]
}

// size
func (ts Trees) Size() int {
	return len(ts)
}

// node root
func (ts Trees) Root() (o *Tree) {
	rt := ts[0].parent
	for rt.parent != nil {
		rt = rt.parent
	}
	return rt
}

// new tree
func NewTree(expr, note string, data any, children []*Tree) (o *Tree) {
	return &Tree{expr: expr, note: note, data: data, parent: nil, children: children}
}

// node expr
func (t *Tree) Expr() (expr string) {
	return t.expr
}

// node note
func (t *Tree) Note() (note string) {
	return t.note
}

// node data
func (t *Tree) Data() (data any) {
	return t.data
}

// node parent
func (t *Tree) Parent() (parent *Tree) {
	dpr(t)
	return t.parent
}

// node expr
func (t *Tree) SetExpr(expr string) (o *Tree) {
	t.expr = expr
	return t
}

// node note
func (t *Tree) SetNote(note string) (o *Tree) {
	t.note = note
	return t
}

// node data
func (t *Tree) SetData(data any) (o *Tree) {
	t.data = data
	return t
}

// node set parent
func (t *Tree) SetParent(parent *Tree) (o *Tree) {
	t.parent = parent
	return t
}

// node prepend child
func (t *Tree) ChildFrontAdd(v any) (o *Tree) {
	switch v.(type) {
	case *Tree:
		v.(*Tree).parent = t
		t.children = am[*Tree](t.children, v.(*Tree))
	case []any:
		va := v.([]any)
		if len(va) == 3 && tn(va[0]) == "string" && tn(va[1]) == "string" {
			expr := va[0].(string)
			note := va[1].(string)
			ct := &Tree{expr: expr, note: note, data: va[3], parent: t}
			t.children = am[*Tree]([]*Tree{ct}, t.children)
		} else {
			E("tree children insert parameter error")
		}
	default:
		E("tree children insert parameter error")
	}
	return t
}

// node append child
func (t *Tree) ChildBackAdd(v any) (o *Tree) {
	switch v.(type) {
	case *Tree:
		v.(*Tree).parent = t
		t.children = am[*Tree](t.children, v.(*Tree))
	case []any:
		va := v.([]any)
		if len(va) == 3 && tn(va[0]) == "string" && tn(va[1]) == "string" {
			expr := va[0].(string)
			note := va[1].(string)
			ct := &Tree{expr: expr, note: note, data: va[3], parent: t}
			t.children = am[*Tree](t.children, ct)
		} else {
			E("tree children insert parameter error")
		}
	default:
		E("tree children insert parameter error")
	}
	return t
}

// node children insert
func (t *Tree) ChildrenInsert(i int, v any) (o *Tree) {
	switch v.(type) {
	case *Tree:
		v.(*Tree).parent = t
		t.children = am[*Tree](t.children[:i], v.(*Tree), t.children[i:])
	case []any:
		va := v.([]any)
		if len(va) == 3 && tn(va[0]) == "string" && tn(va[1]) == "string" {
			expr := va[0].(string)
			note := va[1].(string)
			ct := &Tree{expr: expr, note: note, data: va[3], parent: t}
			t.children = am[*Tree](t.children[:i], ct, t.children[i:])
		} else {
			E("tree children insert parameter error")
		}
	default:
		E("tree children insert parameter error")
	}
	return t
}

// node children delete
func (t *Tree) ChildrenFrontDel(i int) (o *Tree) {
	t.children = t.children[1:]
	return t
}

// node children delete
func (t *Tree) ChildrenBackDel(i int) (o *Tree) {
	t.children = t.children[:len(t.children)-1]
	return t
}

// node children delete
func (t *Tree) ChildrenDel(i int) (o *Tree) {
	t.children = am[*Tree](t.children[:i], t.children[i+1:])
	return t
}

// node sibling first
func (t *Tree) SiblingFirst() (o *Tree) {
	return t.parent.children[0]
}

// node sibling last
func (t *Tree) SiblingLast() (o *Tree) {
	return t.parent.children[len(t.parent.children)-1]
}

// node by name
func (t *Tree) SiblingN(na string) (o *Tree) {
	for _, ch := range t.parent.children {
		if ch.expr == na {
			return ch
		}
	}
	return o
}

// node by regex
func (t *Tree) SiblingR(regex string) (o *Tree) {
	re, ree := regexp.Compile(regex)
	if ree == nil {
		for _, ch := range t.parent.children {
			if re.MatchString(ch.expr) {
				return ch
			}
		}
	}
	return o
}

// node index
func (t *Tree) SiblingI(i int) (o *Tree) {
	return t.parent.children[i]
}

// node by name
func (t *Tree) ChildrenN(na string) (o *Tree) {
	for _, ch := range t.children {
		if ch.expr == na {
			return ch
		}
	}
	return o
}

// node by regex
func (t *Tree) ChildrenR(regex string) (o *Tree) {
	re, ree := regexp.Compile(regex)
	if ree == nil {
		for _, ch := range t.children {
			if re.MatchString(ch.expr) {
				return ch
			}
		}
	}
	return o
}

// node index
func (t *Tree) ChildrenI(i int) (o *Tree) {
	return t.children[i]
}

// node children append
func (t *Tree) ChildrenAppend(ch *Tree) (o *Tree) {
	t.children = append(t.children, ch)
	return t
}

// node parent append
func (t *Tree) ParentAppend(ch *Tree) (o *Tree) {
	t.parent.children = append(t.parent.children, ch)
	return t
}

// sibling prev
func (t *Tree) Prev() (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i-1 >= 0 {
				return t.parent.children[i-1]
			}
		}
	}
	return o
}

// sibling next
func (t *Tree) Next() (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i+1 < len(t.parent.children) {
				return t.parent.children[i-1]
			}
		}
	}
	return o
}

// node siblie insert befor
func (t *Tree) SiblingInsertBefor(v *Tree) (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i-1 >= 0 {
				v.parent = t.parent
				t.parent.children = am[*Tree](t.parent.children[:i], v, t.parent.children[i:])
				return v
			}
		}
	}
	return o
}

// node siblie insert after
func (t *Tree) SiblingInsertAfter(v *Tree) (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i-1 >= 0 {
				v.parent = t.parent
				t.parent.children = am[*Tree](t.parent.children[:i+1], v, t.parent.children[i+1:])
				return v
			}
		}
	}
	return o
}

// node sibling insert at
func (t *Tree) SiblingInsert(i int, v *Tree) (o *Tree) {
	v.parent = t.parent
	t.parent.children = am[*Tree](t.parent.children[:i+1], v, t.parent.children[i+1:])
	return v
}

// node sibling length
func (t *Tree) SiblingLength() (i int) {
	return len(t.parent.children)
}

// node move to parent
func (t *Tree) MoveToParent() (o *Tree) {
	t = t.parent
	return t
}

// node children
func (t *Tree) Children() (o Trees) {
	return Trees(t.children)
}

// node set children
func (t *Tree) SetChildren(ts Trees) (o *Tree) {
	t.children = []*Tree(ts)
	return t
}

// node children first
func (t *Tree) ChildrenFirst() (o *Tree) {
	if len(t.children) > 0 {
		return t.children[0]
	}
	return nil
}

// node children last
func (t *Tree) ChildrenLast() (o *Tree) {
	if len(t.children) > 0 {
		return t.children[len(t.children)-1]
	}
	return nil
}

// node parent children
func (t *Tree) ParentChildren() (o Trees) {
	return Trees(t.parent.children)
}

// node root
func (t *Tree) Root() (o *Tree) {
	rt := t
	for rt.parent != nil {
		rt = rt.parent
	}
	return rt
}

// node move to root
func (t *Tree) MoveToRoot() (o *Tree) {
	rt := t
	for rt.parent != nil {
		rt = rt.parent
	}
	t = rt
	return rt
}

// node path
func (t *Tree) Path(sep string) (o string) {
	rt := t
	o += trs(t.expr) + ty[s](len(t.note) == 0, "", "\t") + trs(t.note)
	for rt.parent != nil {
		rt = rt.parent
		o += sep + trs(t.expr) + ty[s](len(t.note) == 0, "", "\t") + trs(t.note)
	}
	return o
}

// node path chain
func (t *Tree) PathNodes() (o []*Tree) {
	rt := t
	o = append(o, rt)
	for rt.parent != nil {
		rt = rt.parent
		o = append(o, rt)
	}
	return o
}

// node path length
func (t *Tree) PathLen() (o int) {
	rt := t
	for rt.parent != nil {
		rt = rt.parent
		o += 1
	}
	return o
}

// node path
func (t *Tree) NodeGet(path, sep string) (o *Tree) {
	pathls := ssp(path, sep)
	var bprefixslash bool
	var curt *Tree
	if spref(path, sep) {
		bprefixslash = true
		curt = t.Root()
	} else {
		curt = t
	}
	cdirls := t.PathNodes()
	if len(cdirls) > 0 {
		cdirls = cdirls[:len(cdirls)-1]
	}
	if spref(path, sep) {
		if len(cdirls) > 0 {
			cdirls = cdirls[:1]
		}
	}
	for i := 0; i < len(pathls); i++ {
		if pathls[i] == "." || pathls[i] == "" {
			if bprefixslash && len(cdirls) == 0 {
				//cdirls = append(cdirls, "")
			}
		} else if pathls[i] == ".." {
			if len(pathls)-1 >= 0 {
				curt = curt.parent
				cdirls = cdirls[:len(cdirls)-1]
			}
		} else {
			pin := curt.ChildrenN(pathls[i])
			cdirls = append(cdirls, pin)
		}
	}
	return cdirls[len(cdirls)-1]
}

// xpath
var _ xpath.NodeNavigator = &TreeNodeNavigator{}

// TreeDisableSelectorCache will disable caching for the query selector if value is true.
var TreeDisableSelectorCache = false

// TreeSelectorCacheMaxEntries allows how many selector object can be caching. Default is 50.
// Will disable caching if TreeSelectorCacheMaxEntries <= 0.
var TreeSelectorCacheMaxEntries = 1000

var (
	TreeCacheOnce  sync.Once
	TreeCache      *lru.Cache
	TreeCacheMutex sync.Mutex
)

func getQuery(expr string) (*xpath.Expr, error) {
	if TreeDisableSelectorCache || TreeSelectorCacheMaxEntries <= 0 {
		return xpath.Compile(expr)
	}
	TreeCacheOnce.Do(func() {
		TreeCache = lru.New(TreeSelectorCacheMaxEntries)
	})
	TreeCacheMutex.Lock()
	defer TreeCacheMutex.Unlock()
	if v, ok := TreeCache.Get(expr); ok {
		return v.(*xpath.Expr), nil
	}
	v, err := xpath.Compile(expr)
	if err != nil {
		return nil, err
	}
	TreeCache.Add(expr, v)
	return v, nil

}

// TreeCreateXPathNavigator creates a new xpath.TreeNodeNavigator for the specified html.Tree.
func TreeCreateXPathNavigator(top *Tree) *TreeNodeNavigator {
	return &TreeNodeNavigator{cur: top, root: top}
}

// Find is like QueryAll but will panics if `expr` cannot be parsed.
func TreeFind(top *Tree, expr string) []*Tree {
	nodes, err := TreeQueryAll(top, expr)
	if err != nil {
		panic(err)
	}
	return nodes
}

// FindOne is like Query but will panics if `expr` cannot be parsed.
func TreeFindOne(top *Tree, expr string) *Tree {
	node, err := TreeQuery(top, expr)
	if err != nil {
		panic(err)
	}
	return node
}

// QueryAll searches the Tree that matches by the specified XPath expr.
// Return an error if the expression `expr` cannot be parsed.
func TreeQueryAll(top *Tree, expr string) ([]*Tree, error) {
	exp, err := getQuery(expr)
	if err != nil {
		return nil, err
	}
	return TreeQuerySelectorAll(top, exp), nil
}

// Query searches the Tree that matches by the specified XPath expr,
// and returns first element of matched.
func TreeQuery(top *Tree, expr string) (*Tree, error) {
	exp, err := getQuery(expr)
	if err != nil {
		return nil, err
	}
	return TreeQuerySelector(top, exp), nil
}

// QuerySelectorAll searches all of the Tree that matches the specified XPath selectors.
func TreeQuerySelectorAll(top *Tree, selector *xpath.Expr) []*Tree {
	t := selector.Select(TreeCreateXPathNavigator(top))
	var elems []*Tree
	for t.MoveNext() {
		elems = append(elems, (t.Current().(*TreeNodeNavigator)).cur)
	}
	return elems
}

// QuerySelector returns the first matched XML Tree by the specified XPath selector.
func TreeQuerySelector(top *Tree, selector *xpath.Expr) *Tree {
	t := selector.Select(TreeCreateXPathNavigator(top))
	if t.MoveNext() {
		return (t.Current().(*TreeNodeNavigator)).cur
	}
	return nil
}

// TreeNodeNavigator is for navigating JSON document.
type TreeNodeNavigator struct {
	root, cur *Tree
	attri     int
}

func (a *TreeNodeNavigator) Current() *Tree {
	return a.cur
}

func (a *TreeNodeNavigator) NodeType() xpath.NodeType {
	if a.cur.parent == nil {
		return xpath.RootNode
	} else if len(a.cur.children) == 0 {
		return xpath.TextNode
	} else {
		return xpath.ElementNode
	}
}

func (a *TreeNodeNavigator) LocalName() string {
	if a.attri != -1 {
		return a.cur.data.([]string)[a.attri*2]
	}
	return ""
}

func (a *TreeNodeNavigator) Prefix() string {
	return ""
}

func (a *TreeNodeNavigator) Value() string {
	if a.attri != -1 {
		return a.cur.data.([]string)[a.attri*2+1]
	}
	return trs(a.cur.expr) + ty[s](len(a.cur.note) == 0, "", "\t") + trs(a.cur.note)
}

func (a *TreeNodeNavigator) GetValue() interface{} {
	return a.cur.expr
}

func (a *TreeNodeNavigator) Copy() xpath.NodeNavigator {
	n := *a
	return &n
}

func (a *TreeNodeNavigator) MoveToRoot() {
	a.cur = a.root
}

func (a *TreeNodeNavigator) MoveToParent() bool {

	if n := a.cur.parent; n != nil {
		a.cur = n
		if a.attri != -1 {
			a.attri = -1
		}
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveToNextAttribute() bool {
	switch a.cur.data.(type) {
	case []string:
		if a.attri+1 < len(a.cur.data.([]string))/2 {
			a.attri += 1
			return true
		}
	}
	return false
}

func (a *TreeNodeNavigator) MoveToChild() bool {
	if a.attri != -1 {
		return false
	}
	if len(a.cur.children) > 0 {
		a.cur = a.cur.children[0]
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveToFirst() bool {
	if a.attri != -1 || a.cur == a.cur.SiblingFirst() {
		return false
	}
	a.cur = a.cur.parent.children[0]
	return true
}

func (a *TreeNodeNavigator) String() string {
	return a.Value()
}

func (a *TreeNodeNavigator) MoveToNext() bool {
	if a.attri != -1 {
		return false
	}
	if n := a.cur.Next(); n != nil {
		a.cur = n
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveToPrevious() bool {
	if a.attri != -1 {
		return false
	}
	if n := a.cur.Prev(); n != nil {
		a.cur = n
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveTo(other xpath.NodeNavigator) bool {
	node, ok := other.(*TreeNodeNavigator)
	if !ok || node.root != a.root {
		return false
	}
	a.cur = node.cur
	a.attri = node.attri
	return true
}

// tree size
func (t *Tree) ChildrenLength() int {
	return len(t.children)
}
*/

// time funcs
func tzero() time.Time {
	return time.Unix(0, 0)
}

// now
func now() time.Time {
	return time.Now()
}
func nownano() int64 {
	return time.Now().UnixNano()
}
func nowmsec() int64 {
	return time.Now().UnixNano() / 1000
}
func nowMsec() int64 {
	return time.Now().UnixNano() / 1000000
}
func nowsec() int64 {
	return time.Now().Unix()
}
func now3339nano() (st string) {
	return time.Now().Format(time.RFC3339Nano)
}
func now3339() (st string) {
	return time.Now().Format(time.RFC3339)
}

// now time to file name time
func nowfnt() string {
	return time.Now().Format("20060102T150405999999999")
}

func nowfntmsec() string {
	return time.Now().Format("20060102T150405999999")
}

func nowfntMsec() string {
	return time.Now().Format("20060102T150405999")
}

func nowfntsec() string {
	return time.Now().Format("20060102T150405")
}

func tfnt(t time.Time) string {
	return t.Format("20060102T150405999999999")
}

func tfntmsec(t time.Time) string {
	return t.Format("20060102T150405999999")
}

func tfntMsec(t time.Time) string {
	return t.Format("20060102T150405999")
}

func tfntsec(t time.Time) string {
	return t.Format("20060102T150405")
}

func fnt(st string) time.Time {
	tm, _ := time.ParseInLocation("20060102T150405999999999", st, time.Local)
	return tm
}

func fntmsec(st string) time.Time {
	tm, _ := time.ParseInLocation("20060102T150405999999", st, time.Local)
	return tm
}

func fntMsec(st string) time.Time {
	tm, _ := time.ParseInLocation("20060102T150405999", st, time.Local)
	return tm
}

func fntsec(st string) time.Time {
	tm, _ := time.ParseInLocation("20060102T150405", st, time.Local)
	return tm
}

// now time to iso time
func nowiso() string {
	return time.Now().Format("2006-01-02T15:04:05.999999999")
}

func nowisomsec() string {
	return time.Now().Format("2006-01-02T15:04:05.999999")
}

func nowisoMsec() string {
	return time.Now().Format("2006-01-02T15:04:05.999")
}

func nowisosec() string {
	return time.Now().Format("2006-01-02T15:04:05")
}

// time to iso time
func tiso(t time.Time) string {
	return t.Format("2006-01-02T15:04:05.999999999")
}

func tisomsec(t time.Time) string {
	return t.Format("2006-01-02T15:04:05.999999")
}

func tisoMsec(t time.Time) string {
	return t.Format("2006-01-02T15:04:05.999")
}

func tisosec(t time.Time) string {
	return t.Format("2006-01-02T15:04:05")
}

func isot(st string) time.Time {
	tm, _ := time.ParseInLocation("2006-01-02T15:04:05.999999999", st, time.Local)
	return tm
}

func isomsect(st string) time.Time {
	tm, _ := time.ParseInLocation("2006-01-02T15:04:05.999999", st, time.Local)
	return tm
}

func isoMsect(st string) time.Time {
	tm, _ := time.ParseInLocation("2006-01-02T15:04:05.999", st, time.Local)
	return tm
}

func isosect(st string) time.Time {
	tm, _ := time.ParseInLocation("2006-01-02T15:04:05", st, time.Local)
	return tm
}

func rfc3339nanot(st string) (t1 time.Time) {
	t, _ := time.ParseInLocation(time.RFC3339Nano, st, time.Local)
	return t
}

func rfc3339t(st string) (t1 time.Time) {
	t, _ := time.ParseInLocation(time.RFC3339, st, time.Local)
	return t
}

func nanot(v int64) time.Time {
	return time.Unix(0, v)
}

func Msect(v int64) time.Time {
	return time.Unix(0, v*1000)
}

func msect(v int64) time.Time {
	return time.Unix(0, v*1000000)
}

func sect(v int64) time.Time {
	return time.Unix(v, 0)
}

func nanofnt(v int64) string {
	return time.Unix(0, v).Format("20060102T150405999999999")
}

func Msecfnt(v int64) string {
	return time.Unix(0, v*1000).Format("20060102T150405999999999")
}

func msecfnt(v int64) string {
	return time.Unix(0, v*1000000).Format("20060102T150405999999999")
}

func secfnt(v int64) string {
	return time.Unix(v, 0).Format("20060102T150405999999999")
}

func nanofntsec(v int64) string {
	return time.Unix(0, v).Format("20060102T150405")
}

func Msecfntsec(v int64) string {
	return time.Unix(0, v*1000).Format("20060102T150405")
}

func msecfntsec(v int64) string {
	return time.Unix(0, v*1000000).Format("20060102T150405")
}

func secfntsec(v int64) string {
	return time.Unix(v, 0).Format("20060102T150405")
}

func nanoiso(v int64) string {
	return time.Unix(0, v).Format("2006-01-02T15:04:05.999999999")
}

func Mseciso(v int64) string {
	return time.Unix(0, v*1000).Format("2006-01-02T15:04:05.999999999")
}

func mseciso(v int64) string {
	return time.Unix(0, v*1000000).Format("2006-01-02T15:04:05.999999999")
}

func seciso(v int64) string {
	return time.Unix(v, 0).Format("2006-01-02T15:04:05.999999999")
}

func nanoisosec(v int64) string {
	return time.Unix(0, v).Format("2006-01-02T15:04:05")
}

func Msecisosec(v int64) string {
	return time.Unix(0, v*1000).Format("2006-01-02T15:04:05")
}

func msecisosec(v int64) string {
	return time.Unix(0, v*1000000).Format("2006-01-02T15:04:05")
}

func secisosec(v int64) string {
	return time.Unix(v, 0).Format("2006-01-02T15:04:05")
}

func nano3339nano(v int64) string {
	return time.Unix(0, v).Format(time.RFC3339Nano)
}

func Msec3339nano(v int64) string {
	return time.Unix(0, v*1000).Format(time.RFC3339Nano)
}

func msec3339nanot(v int64) string {
	return time.Unix(0, v*1000000).Format(time.RFC3339Nano)
}

func sec3339nano(v int64) string {
	return time.Unix(v, 0).Format(time.RFC3339Nano)
}

func nano3339(v int64) string {
	return time.Unix(0, v).Format(time.RFC3339)
}

func Msec3339(v int64) string {
	return time.Unix(0, v*1000).Format(time.RFC3339)
}

func msec3339(v int64) string {
	return time.Unix(0, v*1000000).Format(time.RFC3339)
}

func sec3339(v int64) string {
	return time.Unix(v, 0).Format(time.RFC3339)
}

func tnano(t time.Time) int64 {
	return t.UnixNano()
}

func tMsec(t time.Time) int64 {
	return t.Unix()*1000000 + d(t.Nanosecond())/1000
}

func tmsec(t time.Time) int64 {
	return t.Unix()*1000 + d(t.Nanosecond())/1000000
}

func tsec(t time.Time) int64 {
	return t.Unix()
}

// path mod time
func pamt(f s) (modtm time.Time) {
	st, ste := os.Stat(f)
	if ste == nil {
		return st.ModTime()
	}
	return modtm
}

// file path mod time
func fimt(f s) (modtm time.Time) {
	st, ste := os.Stat(f)
	if ste == nil {
		return st.ModTime()
	}
	return modtm
}

// dir mod time
func dimt(f s) (modtm time.Time) {
	st, ste := os.Stat(f)
	if ste == nil {
		return st.ModTime()
	}
	return modtm
}

// string to time.Duration=dur;
func sdur(v string) (uv time.Duration) {
	i := 0
	if v[0] == '-' {
		i += 1
	}
	for _, c := range v {
		if c >= '0' && c <= '9' {
			i += 1
		} else {
			break
		}
	}
	uv2, _ := strconv.ParseInt(s(v[:i]), 10, 64)
	return time.Duration(uv2)
}

// dir max mod time
func dimtmax(dir s, mtmaxs ...time.Time) (mt time.Time) {
	st, ste := os.Stat(dir)
	if ste == nil {
		if len(mtmaxs) > 0 {
			mtmaxs[0] = st.ModTime()
		} else {
			if st.ModTime().After(mtmaxs[0]) {
				mtmaxs = append(mtmaxs, st.ModTime())
			}
		}
	}
	subs, _ := os.ReadDir(dir)
	for _, di := range subs {
		if di.IsDir() {
			dimtmax(dir+"/"+di.Name(), mtmaxs...)
		} else {
			st, ste := os.Stat(dir + "/" + di.Name())
			if ste == nil {
				if len(mtmaxs) > 0 {
					mtmaxs[0] = st.ModTime()
				} else {
					if st.ModTime().After(mtmaxs[0]) {
						mtmaxs = append(mtmaxs, st.ModTime())
					}
				}
			}
		}
	}
	return mtmaxs[0]
}

// string to time
func st(v s) (tm time.Time) {
	if len(v) == len("20060102T150405999999999") {
		tm, _ = time.ParseInLocation("20060102T150405999999999", v, time.Local)
	}
	if len(v) == len("20060102T150405999999") {
		tm, _ = time.ParseInLocation("20060102T150405999999", v, time.Local)
	}
	if len(v) == len("20060102T150405999") {
		tm, _ = time.ParseInLocation("20060102T150405999", v, time.Local)
	}
	if len(v) == len("20060102T150405") {
		tm, _ = time.ParseInLocation("20060102T150405", v, time.Local)
	}
	if len(v) == len("D20060102T150405999999999") {
		tm, _ = time.ParseInLocation("D20060102T150405999999999", v, time.Local)
	}
	if len(v) == len("D20060102T150405999999") {
		tm, _ = time.ParseInLocation("D20060102T150405999999", v, time.Local)
	}
	if len(v) == len("D20060102T150405999") {
		tm, _ = time.ParseInLocation("D20060102T150405999", v, time.Local)
	}
	if len(v) == len("D20060102T150405") {
		tm, _ = time.ParseInLocation("D20060102T150405", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05.999999999") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05.999999999", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05.999999") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05.999999", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05.999") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05.999", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05.999999999Z07:00") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05.999999999Z07:00", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05Z07:00") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05Z07:00", v, time.Local)
	}
	return tm
}

// return nano second
func tsub(t time.Time, a any) int64 {
	switch v := a.(type) {
	case time.Time:
		return t.UnixNano() - v.UnixNano()
	case time.Duration:
		return t.Add(-v).UnixNano()
	default:
		return t.UnixNano() - ad(a)
	}
}

// return nano second
func tadd(t time.Time, a any) int64 {
	switch v := a.(type) {
	case time.Time:
		return t.UnixNano() + v.UnixNano()
	case time.Duration:
		return t.Add(v).UnixNano()
	default:
		return t.UnixNano() + ad(a)
	}
}

// time max;
func tmax() time.Time {
	return time.Unix(math.MaxInt64/2, 0)
}

// string parse time;
func spt(s string) (t time.Time) {
	if si(s, " ") == -1 && si(s, "T") == -1 {
		if len(s) == 5 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 8 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if si(s, ":") == -1 {
			if si(s, ".") == -1 {
				return time.Date(0, 0, 0, 0, 0, sI(s), 0, nil)
			} else {
				ls := ssp(s, ".")
				for i := len(ls[1]); i < 9; i += 1 {
					ls[1] += "0"
				}
				return time.Date(0, 0, 0, 0, 0, sI(ls[0]), sI(ls[1]), nil)
			}
		} else {
			min := sfs(s, ":")
			s = s[len(min)+1:]
			if si(s, ".") == -1 {
				return time.Date(0, 0, 0, 0, sI(min), sI(s), 0, nil)
			} else {
				ls := ssp(s, ".")
				for i := len(ls[1]); i < 9; i += 1 {
					ls[1] += "0"
				}
				return time.Date(0, 0, 0, 0, sI(min), sI(ls[0]), sI(ls[1]), nil)
			}
		}
	} else if si(s, "/") == -1 {
		if len(s) == 19 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006-01-02T15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 19 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006-01-02T15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006-01-02", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006-01-02", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if si(s, ".") != -1 && si(s, "Z") == -1 {
			if len(s)-si(s, ".") <= 9 {
				for i := len(s) - si(s, "."); i < 9; i += 1 {
					s += "0"
				}
				t0, te := time.ParseInLocation("2006-01-02T15:04:05.999999999", s, time.Local)
				if te == nil {
					return t0
				}
			}
		}
	} else {
		if len(s) == 19 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006/01/02T15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 19 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006/01/02 15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006/01/02T15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006/01/02 15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006/01/02", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006/01/02", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if si(s, ".") != -1 && si(s, "Z") == -1 {
			if len(s)-si(s, ".") <= 9 {
				for i := len(s) - si(s, "."); i < 9; i += 1 {
					s += "0"
				}
				t0, te := time.ParseInLocation("2006/01/02T15:04:05.999999999", s, time.Local)
				if te == nil {
					return t0
				}
			}
		}
	}
	t0, te := time.Parse(time.RFC3339, s)
	if te == nil {
		return t0
	}
	t0, te = time.Parse(time.RFC3339Nano, s)
	if te == nil {
		return t0
	}
	ds := regexp.MustCompile("(02) (Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) (2006) (15):(04):(05)").FindAllStringSubmatch(s, 1)
	if len(ds) > 0 {
		return time.Date(sI(ds[0][3]), time.Month(monI(ds[0][2])), sI(ds[0][1]), sI(ds[0][4]), sI(ds[0][5]), sI(ds[0][6]), 0, nil)
	}
	return t
}

// string funcs
func s1clo(s1 []s) (r []s) {
	for _, v := range s1 {
		r = append(r, v)
	}
	return r
}

func si(v, f s) int {
	return strings.Index(v, f)
}

// string last index any;
func sli(v, f s) int {
	return strings.LastIndex(v, f)
}

func sia(v, f s) int {
	return strings.IndexAny(v, f)
}

func slia(v, f s) int {
	return strings.LastIndexAny(v, f)
}

// string enquote
func senq(src string) (str string) {
	p := 0
	zv := []byte{'"'}
	for p < len(src) {
		switch src[p] {
		case '\\':
			zv = append(zv, z{'\\', '\\'}...)
			p += 1
		case '"':
			zv = append(zv, z{'\\', '"'}...)
			p += 1
		default:
			zv = append(zv, src[p])
			p += 1
		}
	}
	zv = append(zv, '"')
	return string(zv)
}

// string dequote
func sdeq(src string) (str string) {
	if len(src) >= 2 && src[0] == '"' && src[len(src)-1] == '"' {
		p := 1
		src = src[:len(src)-1]
		zv := []byte{}
		for p < len(src) {
			switch src[p] {
			case '\\':
				p += 1
				switch src[p] {
				case 'x':
					zv = append(zv, byte(hI(src[p+1:p+3])))
					p += 3
				case 'u':
					zv = append(zv, z(s([]rune{rune(hI(src[p+1 : p+9]))}))...)
					p += 9
				case 't':
					zv = append(zv, '\t')
					p += 1
				case 'r':
					zv = append(zv, '\r')
					p += 1
				case 'n':
					zv = append(zv, '\n')
					p += 1
				case '\'':
					zv = append(zv, '\'')
					p += 1
				case '"':
					zv = append(zv, '"')
					p += 1
				case '\\':
					zv = append(zv, '\\')
					p += 1
				default:
					//return nil, errors.New("unescape error at:" + Is(p))
					zv = append(zv, '\\')
					zv = append(zv, src[p])
					p += 1
				}
			default:
				zv = append(zv, src[p])
				p += 1
			}
		}
		return string(zv)
	} else {
		return src
	}
}

// string take front;
func stf(v, f s) s {
	i := strings.Index(v, f)
	if i != -1 {
		return v[:i]
	}
	return v
}

// string take from back;
func stb(v, f s) s {
	i := strings.LastIndex(v, f)
	if i != -1 {
		return v[i+len(f):]
	}
	return v
}

// string take from n;
func stn(v, f s, n int) s {
	lis := ssp(v, f)
	if n >= 0 && n < len(lis) {
		return lis[n]
	}
	return ""
}

func StringsSameCnt(strs ...string) int {
	i := 0
	for ; i < len(strs[0]); i += 1 {
		ch := strs[0][i]
		for n := 1; n < len(strs); n += 1 {
			if i >= len(strs[n]) || strs[n][i] != ch {
				goto end
			}
		}
	}
end:
	return i
}

func strs(v any) s {
	switch e := v.(type) {
	case string:
		return strings.Trim(e, " \r\n\t")
	case []byte:
		return strings.Trim(s(e), " \r\n\t")
	default:
		E("strs type error", tn(v), v)
	}
	return ""
}

// 支持a-zA-Z0-9产生字符串,有'-'时两边不能左小右大;
func RangeStrGen(t string) string {
	tz := []byte{}
	for i := 0; i < len(t); i += 1 {
		if t[i] == '-' && i-1 >= 0 && i+1 < len(t) {
			for j := t[i-1]; j < t[i+1]; j += 1 {
				tz = append(tz, byte(j))
			}
		} else {
			tz = append(tz, t[i])
		}
	}
	return string(tz)
}

// trim string;有'-'时两边不能左小右大;
func str(in any, t s) s {
	tz := RangeStrGen(t)
	switch v := in.(type) {
	case z:
		return strings.Trim(s(v), s(tz))
	case s:
		return strings.Trim(v, s(tz))
	default:
		return strings.Trim(fm("%v", in), s(tz))
	}
}
func strl(v, t s) s {
	t = RangeStrGen(t)
	return strings.TrimLeft(v, t)
}

func strr(v, t s) s {
	t = RangeStrGen(t)
	return strings.TrimRight(v, t)
}

// func ssp(v, f s) []s {
// 	return strings.Split(v, f)
// }

// string regex split
func srs(v any, rs s) []s {
	re, e := regexp.Compile(rs)
	if e == nil {
		switch v.(type) {
		case s:
			return re.Split(v.(s), -1)
		case z:
			return re.Split(s(v.(z)), -1)
		default:
			E("type error", tn(v), v)
		}
	}
	return nil
}

// string split=sp regex
func ssprx(v, rs s) []s {
	re, e := regexp.Compile(rs)
	if e == nil {
		rl := re.Split(v, -1)
		return rl
	}
	return nil
}

// string replace by regexp expression;#1 is match 1
func srex(v s, rs, rep s, n int) s {
	return s(zrex(z(v), rs, rep, n))
}

// string regexp replace find all and replace
func srexi(v s, rs *regexp.Regexp, rep s, n int) s {
	return s(zrexi(z(v), rs, rep, n))
}

// string regex full match replace
func srexf(v s, regex, rep s) s {
	return s(zrexf(z(v), regex, rep))
}

// string regex full match replace
func srexfi(v s, regex *regexp.Regexp, rep s) s {
	return s(zrexfi(z(v), regex, rep))
}

func srm(v, rs s) bool {
	re, e := regexp.Compile(rs)
	if e == nil {
		return re.MatchString(v)
	}
	return false
}

// string has prefix
func shp(v, pre s) bool {
	return strings.HasPrefix(v, pre)
}

// string has suffix
func shs(v, pre s) bool {
	return strings.HasSuffix(v, pre)
}

func scnt(v, f s) int {
	return scnt(v, f)
}

func sjoin(v []s, sep s) (r s) {
	return strings.Join(v, sep)
}

func sz(v s) z {
	return z(v)
}

func ssor(ss []s) {
	sort.Strings(ss)
}

func zi(v z, f any) int {
	switch fv := f.(type) {
	case string:
		return bytes.Index(v, z(fv))
	case []byte:
		return bytes.Index(v, fv)
	case byte:
		return bytes.Index(v, []byte{fv})
	case rune:
		return bytes.Index(v, z(s([]rune{fv})))
	default:
		E("bytes index type error", tn(fv), fv)
	}
	return -1
}

func zli(v z, f any) int {
	switch fv := f.(type) {
	case string:
		return bytes.LastIndex(v, z(fv))
	case []byte:
		return bytes.LastIndex(v, fv)
	case byte:
		return bytes.LastIndex(v, []byte{fv})
	case rune:
		return bytes.LastIndex(v, z(s([]rune{fv})))
	default:
		E("bytes index type error", tn(fv), fv)
	}
	return -1
}

// bytes to lower
func zlo(va []byte) (out z) {
	for i := 0; i < len(va); i += 1 {
		if va[i] >= 'A' && va[i] <= 'Z' {
			va[i] = va[i] + 32
		}
	}
	return va
}

// bytes to upper
func zup(va []byte) (out z) {
	for i := 0; i < len(va); i += 1 {
		if va[i] >= 'a' && va[i] <= 'z' {
			va[i] = va[i] - 32
		}
	}
	return va
}

// bytes has prefix
func zpre(va, pre []byte) bool {
	return bytes.HasPrefix(va, pre)
}

// bytes has suffix
func zsuf(va, pre []byte) bool {
	return bytes.HasSuffix(va, pre)
}

// bytes has prefix string
func zpres(va z, pre s) bool {
	return bytes.HasPrefix(va, []byte(pre))
}

// string prefix within []string;
func zpress(s0 z, sfs []s) string {
	for _, sf := range sfs {
		if bytes.HasPrefix(s0, z(sf)) {
			return sf
		}
	}
	return ""
}

// bytes has suffix string
func zsufs(va z, pre s) bool {
	return bytes.HasSuffix(va, z(pre))
}

// bytes has prefix insensitive
func zprei(va, pre []byte) bool {
	for i := 0; i < len(pre); i += 1 {
		if i < len(va) {
			d := int16(va[i]) - int16(pre[i])
			if !(d == 0 || d == 32 || d == -32) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

// bytes has suffix insensitive
func zsufi(va, pre []byte) bool {
	for i := 0; i < len(pre); i += 1 {
		if i < len(va) {
			d := int16(va[len(va)-len(pre)+i]) - int16(pre[i])
			if !(d == 0 || d == 32 || d == -32) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

func zcmpi(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i += 1 {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// bytes has prefix insensitive
func zpresi(va []byte, pre string) bool {
	for i := 0; i < len(pre); i += 1 {
		if i < len(va) {
			d := int16(va[i]) - int16(pre[i])
			if !(d == 0 || d == 32 || d == -32) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

// bytes has suffix insensitive
func zsufsi(va []byte, pre s) bool {
	for i := 0; i < len(pre); i += 1 {
		if i < len(va) {
			d := int16(va[len(va)-len(pre)+i]) - int16(pre[i])
			if !(d == 0 || d == 32 || d == -32) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

func zia(v z, f any) int {
	switch fv := f.(type) {
	case string:
		return bytes.IndexAny(v, fv)
	case []byte:
		return bytes.IndexAny(v, s(fv))
	case byte:
		return bytes.IndexAny(v, s([]byte{fv}))
	case rune:
		return bytes.IndexAny(v, s([]rune{fv}))
	default:
		E("bytes index type error", tn(fv), fv)
	}
	return -1
}

func zlia(v z, f any) int {
	switch fv := f.(type) {
	case string:
		return bytes.LastIndexAny(v, fv)
	case []byte:
		return bytes.LastIndexAny(v, s(fv))
	case byte:
		return bytes.LastIndexAny(v, s([]byte{fv}))
	case rune:
		return bytes.LastIndexAny(v, s([]rune{fv}))
	default:
		E("bytes index type error", tn(fv), fv)
	}
	return -1
}

func ztrs(v z) z {
	return bytes.Trim(v, " \r\n\t")
}

func ztr(v z, t s) z {
	return bytes.Trim(v, t)
}

func ztrl(v z, t s) z {
	return bytes.TrimLeft(v, t)
}

func ztrr(v z, t s) z {
	return bytes.TrimRight(v, t)
}

//	func zsp(v z, f z) []z {
//		return bytes.Split(v, f)
//	}
func ZSP(s0 z, sep s) []z {
	return bytes.Split(s0, z(sep))
}

func zspn(s0 z, sep s, n int) []z {
	return bytes.SplitN(s0, z(sep), n)
}

// bytes regex split all;
func zsprx(v z, rs s) []s {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.Split(s(v), -1)
	}
	return nil
}

// bytes regex split n;
func zsprxn(v z, rs s, n int) []s {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.Split(s(v), n)
	}
	return nil
}

// bytes find regex all;
func zfdrxa(v z, rs s) []z {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.FindAll(v, -1)
	}
	return nil
}

// bytes replace regex all;
func zrxrpa(v z, rs s, rep s) z {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.ReplaceAll(v, z(rep))
	}
	return nil
}

// bytes regex find all match and replace;
func zrex(source []byte, regex, repw string, n int) []byte {
	re, ree := regexp.Compile(regex)
	if ree != nil {
		panic(ree)
	}
	return zrexi(source, re, repw, n)
}

// bytes reepace by regex express inner;$n引用匹配;
func zrexi(source []byte, re *regexp.Regexp, repw string, n int) []byte {
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(repw); ri += 1 {
		if ri+3 < len(repw) && repw[ri] == '\\' && repw[ri+1] == 'x' && (repw[ri+2] >= '0' && repw[ri+2] <= '9' || repw[ri+2] >= 'a' && repw[ri+2] <= 'f' || repw[ri+2] >= 'A' && repw[ri+2] <= 'F') && (repw[ri+3] >= '0' && repw[ri+3] <= '9' || repw[ri+3] >= 'a' && repw[ri+3] <= 'f' || repw[ri+3] >= 'A' && repw[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(repw[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '\\' && (repw[ri+1] >= '0' && repw[ri+1] <= '9' || repw[ri+1] == '\\' || repw[ri+1] == '#' || repw[ri+1] == '%' || repw[ri+1] == 'n' || repw[ri+1] == 'r' || repw[ri+1] == 't') {
			if repw[ri+1] >= '0' && repw[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, repw[ri+1:ri+2])
				ri += 1
			} else if repw[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if repw[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if repw[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if repw[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if repw[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if repw[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}
		} else if ri+2 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' && repw[ri+1] <= '9' && repw[ri+2] >= '0' && repw[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, repw[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	maes := re.FindAllSubmatchIndex(source, -1)
	var newpath []byte
	tagcnt := 0
	pre := 0
	nn := 0
	for _, ma := range maes {
		newpath = append(newpath, source[pre:ma[0]]...)
		gma := ma
		for _, rl := range rls {
			if len(rl) == 3 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := source[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else if len(rl) == 2 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := source[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else {
				newpath = append(newpath, []byte(rl)...)
			}
		}
		pre = ma[1]
		nn += 1
		if n > 0 && nn >= n {
			break
		}
	}
	newpath = append(newpath, source[pre:]...)
	if tagcnt > 0 && s(newpath) == repw {
		return source
	}
	if len(newpath) == 0 {
		return source
	} else {
		return newpath
	}
}

// bytes full match  regex repalce by expression #0 #1...;
func zrexf(source []byte, find, repw string) []byte {
	re, ree := regexp.Compile(find)
	if ree != nil {
		return source
	}
	return zrexfi(source, re, repw)
}

// bytes replace by regex full match expression;$0引用匹配;
func zrexfi(source []byte, re *regexp.Regexp, repw string) []byte {
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(repw); ri += 1 {
		if ri+3 < len(repw) && repw[ri] == '\\' && repw[ri+1] == 'x' && (repw[ri+2] >= '0' && repw[ri+2] <= '9' || repw[ri+2] >= 'a' && repw[ri+2] <= 'f' || repw[ri+2] >= 'A' && repw[ri+2] <= 'F') && (repw[ri+3] >= '0' && repw[ri+3] <= '9' || repw[ri+3] >= 'a' && repw[ri+3] <= 'f' || repw[ri+3] >= 'A' && repw[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(repw[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '\\' && (repw[ri+1] >= '0' && repw[ri+1] <= '9' || repw[ri+1] == '\\' || repw[ri+1] == '#' || repw[ri+1] == '%' || repw[ri+1] == 'n' || repw[ri+1] == 'r' || repw[ri+1] == 't') {
			if repw[ri+1] >= '0' && repw[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, repw[ri+1:ri+2])
				ri += 1
			} else if repw[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if repw[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if repw[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if repw[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if repw[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if repw[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}

		} else if ri+2 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' && repw[ri+1] <= '9' && repw[ri+2] >= '0' && repw[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, repw[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	gma := re.FindSubmatchIndex(source)
	var newpath []byte
	tagcnt := 0
	for _, rl := range rls {
		if len(rl) == 3 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gma) {
				newpath = append(newpath, []byte(rl)...)
				tagcnt += 1
			} else {
				mastr := source[gma[2*maind]:gma[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else if len(rl) == 2 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gma) {
				newpath = append(newpath, []byte(rl)...)
				tagcnt += 1
			} else {
				mastr := source[gma[2*maind]:gma[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else {
			newpath = append(newpath, []byte(rl)...)
		}
	}
	if tagcnt > 0 && s(newpath) == repw {
		return source
	}
	if len(newpath) == 0 {
		return source
	} else {
		return newpath
	}
}

// bytes repace by regex full match expression;#n引用匹配;
func zrexfma(source []byte, gmaes []int, repw string) []byte {
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(repw); ri += 1 {
		if ri+3 < len(repw) && repw[ri] == '\\' && repw[ri+1] == 'x' && (repw[ri+2] >= '0' && repw[ri+2] <= '9' || repw[ri+2] >= 'a' && repw[ri+2] <= 'f' || repw[ri+2] >= 'A' && repw[ri+2] <= 'F') && (repw[ri+3] >= '0' && repw[ri+3] <= '9' || repw[ri+3] >= 'a' && repw[ri+3] <= 'f' || repw[ri+3] >= 'A' && repw[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(repw[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '\\' && (repw[ri+1] >= '0' && repw[ri+1] <= '9' || repw[ri+1] == '\\' || repw[ri+1] == '#' || repw[ri+1] == '%' || repw[ri+1] == 'n' || repw[ri+1] == 'r' || repw[ri+1] == 't') {
			if repw[ri+1] >= '0' && repw[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, repw[ri+1:ri+2])
				ri += 1
			} else if repw[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if repw[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if repw[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if repw[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if repw[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if repw[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}

		} else if ri+2 < len(repw) && (repw[ri] == '#' || repw[ri] == '\\') && repw[ri+1] >= '0' && repw[ri+1] <= '9' && repw[ri+2] >= '0' && repw[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(repw) && (repw[ri] == '#' || repw[ri] == '\\') && repw[ri+1] >= '0' && repw[ri+1] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, repw[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	var newpath []byte
	tagcnt := 0
	for _, rl := range rls {
		if len(rl) == 3 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gmaes) {
				newpath = append(newpath, []byte(rl)...)
				tagcnt += 1
			} else {
				mastr := source[gmaes[2*maind]:gmaes[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else if len(rl) == 2 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gmaes) {
				newpath = append(newpath, []byte(rl)...)
				tagcnt += 1
			} else {
				mastr := source[gmaes[2*maind]:gmaes[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else {
			newpath = append(newpath, []byte(rl)...)
		}
	}
	if s(newpath) == repw && tagcnt > 0 {
		return source
	}
	if len(newpath) == 0 {
		return source
	} else {
		return newpath
	}
}

// bytes replace by regex find all math;#n引用匹配;正则表达式查找所有的匹配结果替换;regexp sub match all replace with;
func zrxrpma(source []byte, maes [][]int, repw string) []byte {
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(repw); ri += 1 {
		if ri+3 < len(repw) && repw[ri] == '\\' && repw[ri+1] == 'x' && (repw[ri+2] >= '0' && repw[ri+2] <= '9' || repw[ri+2] >= 'a' && repw[ri+2] <= 'f' || repw[ri+2] >= 'A' && repw[ri+2] <= 'F') && (repw[ri+3] >= '0' && repw[ri+3] <= '9' || repw[ri+3] >= 'a' && repw[ri+3] <= 'f' || repw[ri+3] >= 'A' && repw[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(repw[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '\\' && (repw[ri+1] >= '0' && repw[ri+1] <= '9' || repw[ri+1] == '\\' || repw[ri+1] == '#' || repw[ri+1] == '%' || repw[ri+1] == 'n' || repw[ri+1] == 'r' || repw[ri+1] == 't') {
			if repw[ri+1] >= '0' && repw[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, repw[ri+1:ri+2])
				ri += 1
			} else if repw[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if repw[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if repw[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if repw[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if repw[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if repw[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}

		} else if ri+2 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' && repw[ri+1] <= '9' && repw[ri+2] >= '0' && repw[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, repw[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	var newctt []byte
	pre := 0
	tagcnt := 0
	for _, gma := range maes {
		newctt = append(newctt, source[pre:gma[0]]...)
		src := source[gma[0]:gma[1]]
		pre = gma[1]
		var newpath []byte
		for _, rl := range rls {
			if len(rl) == 3 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := src[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else if len(rl) == 2 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := src[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else {
				newpath = append(newpath, []byte(rl)...)
			}
		}
		newctt = append(newctt, newpath...)
	}
	if tagcnt > 0 && repw == s(newctt) {
		return source
	}
	newctt = append(newctt, source[pre:]...)
	return newctt
}

// bytes test regex match;
func stestrx(v s, rs s) bool {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.MatchString(v)
	}
	return false
}

// bytes test regex match;
func ztestrx(v z, rs s) bool {
	re, e := regexp.Compile(s(rs))
	if e == nil {
		return re.Match(v)
	}
	return false
}

// bytes has prefix;
func zhp(v z, pre s) bool {
	return bytes.HasPrefix(v, z(pre))
}

// bytes has suffix;
func zhs(v z, suf s) bool {
	return bytes.HasSuffix(v, z(suf))
}

// bytes count bytes;
func zcnt(v, f z) int {
	return cnt(v, f)
}

// repeat bytes ;
func rez(v z, n int) z {
	return repeat(v, n)
}

// repeat strings ;
func res(a any, n int) s {
	var v string
	switch va := a.(type) {
	case byte:
		v = s([]byte{va})
	case rune:
		v = s([]rune{va})
	default:
		v = as(a)
	}
	sv := []byte{}
	for i := 0; i < n; i += 1 {
		sv = append(sv, z(v)...)
	}
	return s(sv)
}

// [][]byte quick sort
func zqs(ss []z) {
	qs[[]byte](zcmp, ss)
}

// type bit number
func tybn(a any) d {
	return d(reflect.TypeOf(a).Bits())
}

// integer and unsigned bit get
func BitGet[T Integer](val T, start, end int64) T {
	return val << (tybn(val) - end) >> (start + (tybn(val) - end))
}

// integer and unsigned bits put
func BitPut[T Integer](val T, start, end int64, svin T) T {
	x := ^(((T(1) << (end - start)) - 1) << start)
	return (val & x) | ((svin & ((1 << (end - start)) - 1)) << start)
}

func zgn[A Number](b []byte, start, end A) (val A) {
	return A(zgu(b, u(start), u(end)))
}

// bytes get uint64; 0 from b left to right;if b length 0 return 0;
func zgu(b []byte, start, end uint64) (val uint64) {
	if len(b) == 0 || start == end {
		return 0
	}
	n := start / 8
	valn := end - start
	lcnt := modmiss[uint64](start, 8)
	//wpr("zgu n",n,"valn",valn,"lcnt",lcnt)
	if valn < 8 && valn <= lcnt {
		if end%8 != 0 {
			//wpr("zgu b[n]",b[n], I(start%8), I(end%8))
			return uint64(uumg(b[n], I(start%8), I(end%8)))
		} else {
			//wpr("zgu b[n]",b[n], I(start%8), I(8))
			return uint64(uumg(b[n], I(start%8), I(8)))
		}
	} else {
		if lcnt > 0 {
			val = uint64(uurg(b[n], I(lcnt))) << (valn - lcnt)
			//wpr("zgu val",val)
			n += 1
		}
		n2 := (valn - lcnt) / 8
		for i := uint64(0); i < n2; i += 1 {
			val |= uint64(b[n+i]) << (valn - (lcnt + (i+1)*8))
			//wpr("zgu val",val)
		}
		if (valn-lcnt)%8 > 0 {
			m := n + n2
			val |= uint64(uulg(b[m], I(valn-lcnt)%8))
			//wpr("zgu val",val)
		}
		//wpr("zgu val",val)
		return val
	}
}

// bytes set uint64;
func zsn[A Number](b []byte, start, end, val A) error {
	return zsu(b, u(start), u(end), u(val))
}
func zsu(b []byte, start, end, val uint64) error {
	if start == end {
		return nil
	}
	n := start / 8
	valn := end - start
	lcnt := modmiss[uint64](start, 8)
	if valn <= 8 && valn <= lcnt {
		if end%8 != 0 {
			b[n] = uums(b[n], int(start%8), int(end%8), byte(val))
		} else {
			b[n] = uums(b[n], int(start%8), int(8), byte(val))
		}
		return nil
	} else {
		if lcnt > 0 {
			b[n] = uurs(b[n], int(lcnt), byte(val>>(valn-lcnt)))
			n += 1
		}
		n2 := (valn - lcnt) / 8
		for i := u0; i < n2; i += 1 {
			b[n+i] = byte(val >> (valn - (lcnt + (i+1)*8)))
		}
		if (valn-lcnt)%8 != 0 {
			m := n + n2
			b[m] = uuls(b[m], int(valn-lcnt)%8, byte(val))
		}
		return nil
	}
}

func zputdle(v z, start, cnt, val int64) (er error) {
	for i := d0; i < cnt; i += 1 {
		v[start+i] = byte(val >> i)
	}
	return er
}

func zputdbe(v z, start, cnt, val int64) (er error) {
	for i := d0; i < cnt; i += 1 {
		v[start+i] = byte(val >> (cnt - i - 1))
	}
	return er
}

func zgetdle(v z, start, cnt int64) (val int64) {
	for i := d0; i < cnt; i += 1 {
		val |= int64(v[start+i]) << i
	}
	return val
}

func zgetdbe(v z, start, cnt int64) (val int64) {
	for i := d0; i < cnt; i += 1 {
		val |= int64(v[start+i]) << (cnt - i - 1)
	}
	return val
}

func zputd(b z, start, end, val int64) error {
	return zsn[int64](b, start, end, val)
	// n := start / 8
	// if start%8 != 0 {
	// 	scnt := 8 - start%8
	// 	if end-start < scnt {
	// 		scnt = end - start
	// 	}
	// 	if end-start <= 8 && end < start+(8-start%8) {
	// 		b[n] = uums(b[n], int(start%8), int(end%8-start%8), byte(val))
	// 		return nil
	// 	}
	// 	b[n] = uurs(b[n], int(scnt), byte(val>>(end-start-scnt)))
	// 	n2 := (end - start - (8 - start%8)) / 8
	// 	for i := d0; i < n2; i += 1 {
	// 		b[n+i+1] = byte(val >> ((end - start) - (scnt + i*8) - 8))
	// 	}
	// 	if (end-start-scnt)%8 != 0 {
	// 		m := n + n2 + 1
	// 		if ((end-start)-(8-start%8))%8 >= 0 {
	// 			b[m] = uuls(b[m], int(end-start-scnt)%8, byte(val))
	// 		}
	// 	}
	// 	return nil
	// } else {
	// 	n2 := (end - start) / 8
	// 	for i := d0; i < n2; i += 1 {
	// 		b[n+i] = byte(val >> ((end - start) - i*8 - 8))
	// 	}
	// 	if end%8 != 0 {
	// 		m := n + n2
	// 		mv := 8 - start%8
	// 		if mv == 8 {
	// 			mv = 0
	// 		}
	// 		b[m] = uuls(b[m], int((end-start)-mv)%8, byte(val))
	// 	}
	// 	return nil
	// }
}

// bytes get int64
func zgetd(b z, start, end int64) (val int64) {
	return zgn[int64](b, start, end)
	// if len(b) == 0 {
	// 	return 0
	// }
	// n := start / 8
	// if start%8 == 0 {
	// 	n2 := (end - start) / 8
	// 	for i := int64(0); i < n2; i += 1 {
	// 		val = val<<8 | int64(b[n+i])
	// 	}
	// 	if end%8 != 0 {
	// 		val = val<<((end-start)%8) | int64(b[n+n2]>>(int(end-start)%8))
	// 	}
	// 	return val
	// } else {
	// 	lsiz := 8 - start%8
	// 	if end-start < lsiz {
	// 		lsiz = end - start
	// 		return d(b[n]<<start%8) >> (8 - (start%8 + lsiz))
	// 	} else {
	// 		val = int64((b[n] << (8 - lsiz)) >> lsiz)
	// 	}
	// 	n2 := ((end - start) - lsiz) / 8
	// 	for i := int64(0); i < n2; i += 1 {
	// 		val = val<<8 | int64(b[n+i+1])
	// 	}
	// 	if end%8 != 0 {
	// 		if ((end-start)-lsiz)%8 >= 0 {
	// 			val = val<<(((end-start)-lsiz)%8) | int64(b[n+n2+1]>>(int((end-start)-lsiz)%8))
	// 		}
	// 	}
	// 	return val
	// }
}

// integer put bit right start
func putrs[T Integer](val, start, end, sv T) T {
	o1 := val << (reflect.TypeOf(val).Bits() - I(start)) >> (reflect.TypeOf(val).Bits() - I(start))
	sv = sv << (reflect.TypeOf(val).Bits() - I(end-start)) >> end
	o3 := val >> end << end
	return o1 | sv | o3
}

// integer get bit right start
func getrs[T Integer](val, start, end T) T {
	return val << (reflect.TypeOf(val).Bits() - I(end)) >> (reflect.TypeOf(val).Bits() - I(end-start))
}

// integer put bit left start
func putls[T Integer](val, start, end, sv T) T {
	o1 := val >> (reflect.TypeOf(val).Bits() - I(start)) << (reflect.TypeOf(val).Bits() - I(start))
	sv = sv << (reflect.TypeOf(val).Bits() - I(end-start)) >> start
	o3 := val << end >> end
	return o1 | sv | o3
}

// integer get bit left start
func getls[T Integer](val, start, end T) T {
	return val << start >> (reflect.TypeOf(val).Bits() - I(end-start))
}

// bytes cloe
func zclo(a z) z {
	v := make(z, len(a))
	copy(v, a)
	return v
}

// bytes step clone bytes
func zstepclo(bs []byte) []byte {
	bs2 := make([]byte, numstep[int](len(bs), 512))
	copy(bs2, bs)
	bs2 = bs2[:len(bs)]
	return bs2
}

// bytes cap all clone
func zcapclo(a z) z {
	v := make(z, cap(a))
	copy(v[:cap(v)], a[:cap(a)])
	return v[:len(a)]
}

// char is punct
func isp(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	return unicode.IsPunct(c)
}

// char is english alpha
func isa(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' {
		return true
	}
	return false
}

// char is alpha upper
func isup(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= 'A' && c <= 'Z' {
		return true
	}
	return false
}

// char is alpha lower
func islo(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= 'a' && c <= 'z' {
		return true
	}
	return false
}

// is alpha digit
func isad(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
		return true
	}
	return false
}

// is digit
func isd(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= '0' && c <= '9' {
		return true
	}
	return false
}

// char is ident rune of english or chinese char or digit or _ string;
func isid(v any) bool {
	var c rune
	switch q := v.(type) {
	case s:
		rs := []rune(q)
		if len(rs) == 0 {
			return false
		}
		for _, r := range rs {
			if !(isa(r) || isd(r) || cncharsm[r] || r == '_') {
				return false
			}
		}
		return true
	case z:
		rs := []rune(s(q))
		if len(rs) == 0 {
			return false
		}
		for _, r := range rs {
			if !(isa(r) || isd(r) || cncharsm[r] || r == '_') {
				return false
			}
		}
		return true
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if isa(c) || isd(c) || cncharsm[c] || c == '_' {
		return true
	}
	return false
}

// char is english or chinese char or digit
func isecd(v any) bool {
	var c rune
	switch q := v.(type) {
	case s:
		rs := []rune(q)
		if len(rs) == 0 {
			return false
		}
		for _, r := range rs {
			if !(isa(r) || isd(r) || cncharsm[r]) {
				return false
			}
		}
		return true
	case z:
		rs := []rune(s(q))
		if len(rs) == 0 {
			return false
		}
		for _, r := range rs {
			if !(isa(r) || isd(r) || cncharsm[r]) {
				return false
			}
		}
		return true
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if cncharsm == nil {
		loadcncharsm()
	}
	if isa(c) || isd(c) || cncharsm[c] {
		return true
	}
	return false
}

// char is english or chinese char
func isec(v any) bool {
	var c rune
	switch q := v.(type) {
	case s:
		rs := []rune(q)
		if len(rs) == 0 {
			return false
		}
		for _, r := range rs {
			if !(isa(r) || cncharsm[r]) {
				return false
			}
		}
		return true
	case z:
		rs := []rune(s(q))
		if len(rs) == 0 {
			return false
		}
		for _, r := range rs {
			if !(isa(r) || cncharsm[r]) {
				return false
			}
		}
		return true
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if cncharsm == nil {
		loadcncharsm()
	}
	if isa(c) || cncharsm[c] {
		return true
	}
	return false
}

// char is chinese char
func iscn(v any) bool {
	var c rune
	switch q := v.(type) {
	case s:
		rs := []rune(q)
		if len(rs) == 0 {
			return false
		}
		for _, r := range rs {
			if !(cncharsm[r]) {
				return false
			}
		}
		return true
	case z:
		rs := []rune(s(q))
		if len(rs) == 0 {
			return false
		}
		for _, r := range rs {
			if !(cncharsm[r]) {
				return false
			}
		}
		return true
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if cncharsm == nil {
		loadcncharsm()
	}
	return cncharsm[c]
}

// char is tab or blank
func istb(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	case s:
		if len(q) == 0 {
			return false
		}
		for _, c := range q {
			if !(c == ' ' || c == '\t') {
				return false
			}
		}
		return true
	case z:
		if len(q) == 0 {
			return false
		}
		for _, c := range q {
			if !(c == ' ' || c == '\t') {
				return false
			}
		}
		return true
	default:
		E("type error", tn(v), v)
	}
	if c == ' ' || c == '\t' {
		return true
	}
	return false
}

// char is white space;
func isws(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	case s:
		if len(q) == 0 {
			return false
		}
		for _, c := range q {
			if !(c == ' ' || c == '\r' || c == '\n' || c == '\t') {
				return false
			}
		}
		return true
	case z:
		if len(q) == 0 {
			return false
		}
		for _, c := range q {
			if !(c == ' ' || c == '\r' || c == '\n' || c == '\t') {
				return false
			}
		}
		return true
	default:
		E("type error", tn(v), v)
	}
	if c == ' ' || c == '\r' || c == '\n' || c == '\t' {
		return true
	}
	return false
}

// char is newline space;
func isns(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	case s:
		if len(q) == 0 {
			return false
		}
		nlcnt := 0
		for _, c := range q {
			switch c {
			case ' ', '\t':
				continue
			case '\r', '\n':
				nlcnt += 1
			default:
				return false
			}
		}
		if nlcnt > 0 {
			return true
		}
		return false
	case z:
		if len(q) == 0 {
			return false
		}
		nlcnt := 0
		for _, c := range q {
			switch c {
			case ' ', '\t':
				continue
			case '\r', '\n':
				nlcnt += 1
			default:
				return false
			}
		}
		if nlcnt > 0 {
			return true
		}
		return false
	default:
		E("type error", tn(v), v)
	}
	if c == '\r' || c == '\n' {
		return true
	}
	return false
}

func loadcncharsm() {
	cncres := []rune(cnchars)
	for i := 0; i < len(cncres); i += 1 {
		cncharsm[cncres[i]] = true
	}
}

// rune to lower
func rulo(c rune) rune {
	if ruisup(c) {
		return c + 32
	}
	return c
}

// rune to upper
func ruup(c rune) rune {
	if ruislo(c) {
		return c - 32
	}
	return c
}

// byte to lower
func uulo(c byte) byte {
	if uuisup(c) {
		return c + 32
	}
	return c
}

// byte to upper
func uuup(c byte) byte {
	if uuislo(c) {
		return c - 32
	}
	return c
}

// string print
func sp(f s, vals ...any) s {
	return fmt.Sprintf(f, vals...)
}

func shex(a s) s {
	v := z{}
	sz := z(a)
	for i := 0; i < len(sz); i += 1 {
		v = append(v, z(sp("%02X", sz[i]))...)
	}
	return s(v)
}

func zhex(sz z) s {
	v := z{}
	for i := 0; i < len(sz); i += 1 {
		v = append(v, z(sp("%02X", sz[i]))...)
	}
	return s(v)
}

func fhex(fv f) s {
	a8 := math.Float64bits(fv)
	sz := make(z, 8)
	binary.BigEndian.PutUint64(sz, u(a8))
	v := z{}
	for i := 0; i < len(sz); i += 1 {
		v = append(v, z(sp("%02X", sz[i]))...)
	}
	return s(v)
}

func Ihex(iv int) s {
	sz := make(z, 8)
	binary.BigEndian.PutUint64(sz, u(iv))
	v := z{}
	for i := 0; i < len(sz); i += 1 {
		v = append(v, z(sp("%02X", sz[i]))...)
	}
	return s(v)
}

// file name funcs;fn=file_name;
// file name from now time
// file name standardise
func fnstd(namedata string) string {
	namedata = regexp.MustCompile("[ \\r\\t\\n:\\?\\\\\\/\\\"<>\\|\\*]+").ReplaceAllString(namedata, " ")
	namedata = strings.Trim(namedata, " \r\n\t")
	namedata = strings.TrimRight(namedata, ".")
	for i := len(namedata) - 1; i >= 0; i-- {
		if namedata[i] >= 0 && namedata[i] < 32 || namedata[i] == '<' || namedata[i] == '>' || namedata[i] == '|' || namedata[i] == '/' || namedata[i] == '\\' || namedata[i] == ':' || namedata[i] == '?' || namedata[i] == '"' || namedata[i] == '*' || namedata[i] == '%' {
			namedata = namedata[:i] + "%" + fmt.Sprintf("%02x", namedata[i]) + namedata[i+1:]
		}
	}
	namedata = regexp.MustCompile("[ \r\n\t]*/[ \r\n\t]*").ReplaceAllString(namedata, "/")
	return namedata
}

// file naame enode
func fnen(namedata string) string {
	for i := len(namedata) - 1; i >= 0; i-- {
		if namedata[i] >= 0 && namedata[i] < 32 || namedata[i] >= 128 || namedata[i] == '/' || namedata[i] == '\\' || namedata[i] == ':' || namedata[i] == '?' || namedata[i] == '"' || namedata[i] == '%' || namedata[i] == '&' || namedata[i] == '=' || namedata[i] == '$' || namedata[i] == '#' || namedata[i] == '^' || namedata[i] == '{' || namedata[i] == '}' || namedata[i] == ',' || namedata[i] == ';' || namedata[i] == '+' || namedata[i] == '*' || namedata[i] == '<' || namedata[i] == '>' || namedata[i] == '|' {
			namedata = namedata[:i] + "%" + fmt.Sprintf("%02x", namedata[i]) + namedata[i+1:]
		}
	}
	return namedata
}

// file naame decode
func fnde(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '%' && i+3 <= len(name) && (name[i+1] >= '0' && name[i+1] <= '9' || name[i+1] >= 'a' && name[i+1] <= 'f' || name[i+1] >= 'A' && name[i+1] <= 'F') && (name[i+2] >= '0' && name[i+2] <= '9' || name[i+2] >= 'a' && name[i+2] <= 'f' || name[i+2] >= 'A' && name[i+2] <= 'F') {
			val, vale := strconv.ParseInt(name[i : i+3][1:], 16, 32)
			if vale == nil {
				name = name[:i] + string([]byte{byte(val)}) + name[i+3:]
			}
		}
	}
	return name
}

// file name encode filename
func fienfn(fp string) string {
	name := fp
	fpi := slia(fp, "/\\")
	if fpi != -1 {
		name = fp[fpi+1:]
	}
	fpdi := fp[:fpi+1]
	newnbs := make([]byte, len(name)*3)
	i := 0
	if len(name) > 0 && name[len(name)-1] == '.' {
		name = name[:len(name)-1] + fmt.Sprintf("%%%02x", '.')
	}
	for ; i < len(name); i += 1 {
		if name[i] >= 0 && name[i] < 32 || name[i] == 127 || name[i] == '\\' || name[i] == '/' || name[i] == '|' || name[i] == ':' || name[i] == '*' || name[i] == '?' || name[i] == '<' || name[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		} else if name[i] == '%' {
			newnbs = append(newnbs, []byte("%%")...)
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	if len(name) > 0 && name[0] == ' ' {
		newnbs = append([]byte("%20"), newnbs[1:]...)
	}
	if len(name)-1 >= 0 && name[len(name)-1] == ' ' {
		newnbs = append(newnbs[:len(newnbs)-1], []byte("%20")...)
	}
	rightdotcnt := 0
	for i := len(newnbs) - 1; i >= 0; i-- {
		if newnbs[i] == '.' {
			rightdotcnt += 1
		} else {
			break
		}
	}
	if rightdotcnt > 0 {
		newnbs = newnbs[:len(newnbs)-rightdotcnt]
		for i := 0; i < rightdotcnt; i++ {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		}
	}
	return fpdi + string(newnbs)
}

// file path name decode filename
func fidefn(fp string) string {
	name := fp
	fpi := slia(fp, "/\\")
	if fpi != -1 {
		name = fp[fpi+1:]
	}
	fpdi := fp[:fpi+1]
	newnbs := []byte{}
	for i := 0; i < len(name); i += 1 {
		if name[i] == '%' {
			if i+1 < len(name) && name[i+1] == '%' {
				newnbs = append(newnbs, '%')
				i += 1
			} else if i+3 <= len(name) {
				hex := name[i+1 : i+3]
				val, vale := strconv.ParseInt(hex, 16, 32)
				if vale == nil {
					newnbs = append(newnbs, byte(val))
					i += 2
				} else {
					newnbs = append(newnbs, '%')
				}
			} else {
				newnbs = append(newnbs, '%')
			}
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	return fpdi + string(newnbs)
}

// encode file name=fn
func enfn(name string) string {
	var newnbs z
	i := 0
	if len(name) > 0 && name[len(name)-1] == '.' {
		name = name[:len(name)-1] + fmt.Sprintf("%%%02x", '.')
	}
	for ; i < len(name); i += 1 {
		if name[i] >= 0 && name[i] < 32 || name[i] == 127 || name[i] == '\\' || name[i] == '/' || name[i] == '|' || name[i] == ':' || name[i] == '*' || name[i] == '?' || name[i] == '<' || name[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		} else if name[i] == '%' {
			newnbs = append(newnbs, []byte("%%")...)
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	if len(name) > 0 && name[0] == ' ' {
		newnbs = append([]byte("%20"), newnbs[1:]...)
	}
	if len(name)-1 >= 0 && name[len(name)-1] == ' ' {
		newnbs = append(newnbs[:len(newnbs)-1], []byte("%20")...)
	}
	rightdotcnt := 0
	for i := len(newnbs) - 1; i >= 0; i-- {
		if newnbs[i] == '.' {
			rightdotcnt += 1
		} else {
			break
		}
	}
	if rightdotcnt > 0 {
		newnbs = newnbs[:len(newnbs)-rightdotcnt]
		for i := 0; i < rightdotcnt; i++ {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		}
	}
	str := string(newnbs)
	return str
}

// decode file name=fn
func defn(name string) string {
	newnbs := []byte{}
	for i := 0; i < len(name); i += 1 {
		if name[i] == '%' {
			if i+1 < len(name) && name[i+1] == '%' {
				newnbs = append(newnbs, '%')
				i += 1
			} else if i+3 <= len(name) {
				hex := name[i+1 : i+3]
				val, vale := strconv.ParseInt(hex, 16, 32)
				if vale == nil {
					newnbs = append(newnbs, byte(val))
					i += 2
				} else {
					newnbs = append(newnbs, '%')
				}
			} else {
				newnbs = append(newnbs, '%')
			}
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	return string(newnbs)
}

// base64
func b64en(v z) (r s) {
	return base64.StdEncoding.EncodeToString(v)
}

func b64de(v s) (r z) {
	r, _ = base64.StdEncoding.DecodeString(v)
	return r
}

// go routine id
func gid() int {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	idField := strings.Fields(strings.TrimPrefix(string(buf[:n]), "goroutine "))[0]
	id, err := strconv.Atoi(idField)
	if err != nil {
		E(fmt.Sprintf("cannot get goroutine id: %v", err))
	}
	return id
}

// quicksort and intersect
func qsintersect[T any](cmpf func(a, b T) int, valss ...[]T) (c []T) {
	sortedvss := [][]T{}
	for _, a := range valss {
		a1 := qs[T](cmpf, a)
		sortedvss = append(sortedvss, a1)
	}
	return intersect[T](cmpf, sortedvss...)
}

// direct intersect
func intersect[T any](cmpf func(a, b T) int, sortedvss ...[]T) (c []T) {
	aslen := make([]int, len(sortedvss))
	aseof := func(asle []int) bool {
		for n, i := range asle {
			if i >= len(sortedvss[n]) {
				return true
			}
		}
		return false
	}
	tf := make([]T, len(sortedvss))
	for true {
		if aseof(aslen) {
			break
		}
		tf = tf[:0]
		for n, _ := range sortedvss {
			tf = append(tf, sortedvss[n][aslen[n]])
		}
		tf = qs[T](cmpf, tf)
		if len(tf)-1 < 0 {
			return nil
		}
		mv := tf[len(tf)-1]
		bs := true
		for i := 0; i < len(tf); i += 1 {
			if cmpf(tf[i], mv) != 0 {
				bs = false
				break
			}
		}
		if bs {
			for n, _ := range aslen {
				aslen[n] += 1
			}
			c = append(c, mv)
		} else {
			for n, _ := range sortedvss {
				for aslen[n] < len(sortedvss[n]) && cmpf(sortedvss[n][aslen[n]], mv) < 0 {
					aslen[n] += 1
				}
			}
		}
	}
	return c
}

func zsortn(v z, n int) z {
	left := 0
	right := len(v)/n - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p*n : p*n+n]
	i, j := left, right
	for i <= j {
		for j >= p && bytes.Compare(v[j*n:j*n+n], temp) >= 0 {
			j--
		}
		if j > p {
			copy(v[p*n:p*n+n], v[j*n:j*n+n])
			p = j
		}
		for i <= p && bytes.Compare(v[i*n:i*n+n], temp) <= 0 {
			i++
		}
		if i < p {
			copy(v[p*n:p*n+n], v[i*n:i*+n])
			p = i
		}
	}
	copy(v[p*n:p*n+n], temp)
	if p-left > 1 {
		zsortn(v[left*n:p*n], n)
	}
	if right-p > 1 {
		zsortn(v[p*n+n:right*n+n], n)
	}
	return v
}

// sort [][]bytes
func zzsort(v []z) []z {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && zcmp(v[j], temp) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && zcmp(v[i], temp) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		zzsort(v[left:p])
	}
	if right-p > 1 {
		zzsort(v[p+1 : right+1])
	}
	return v
}

// bytes integer usorted intersect
func zits(n int, valss ...[]byte) (c []byte) {
	sortedvss := [][]byte{}
	for _, a := range valss {
		a1 := zsortn(a, n)
		sortedvss = append(sortedvss, a1)
	}
	return zzsortintersect(n, sortedvss...)
}

// bytes integer sorted intersect
func zzsortintersect(n int, sortedvss ...[]byte) (c []byte) {
	aslen := make([]int, len(sortedvss))
	aseof := func(asle []int) bool {
		for n, i := range asle {
			if i >= len(sortedvss[n]) {
				return true
			}
		}
		return false
	}
	tf := make([][]byte, len(sortedvss))
	for true {
		if aseof(aslen) {
			break
		}
		tf = tf[:0]
		for m, _ := range sortedvss {
			tf = append(tf, sortedvss[m][aslen[m]*n:aslen[m]*n+n])
		}
		tf = zzsort(tf)
		if len(tf)-1 < 0 {
			return nil
		}
		mv := tf[len(tf)-1]
		bs := true
		for i := 0; i < len(tf); i += 1 {
			if zcmp(tf[i], mv) != 0 {
				bs = false
				break
			}
		}
		if bs {
			for m, _ := range aslen {
				aslen[m] += 1
			}
			c = append(c, mv...)
		} else {
			for m, _ := range sortedvss {
				for aslen[m] < len(sortedvss[m]) && zcmp(sortedvss[m][aslen[m]*n:aslen[m]*n+n], mv) < 0 {
					aslen[m] += 1
				}
			}
		}
	}
	return c
}

// file funcs; fi=fle_path;
// file name dot replace;
func firpdot(fipa, repwith string) string {
	di := strings.LastIndex(fipa, ".")
	if di == -1 {
		if strings.HasSuffix(repwith, ".") {
			return fipa + repwith[:len(repwith)-1]
		} else {
			return fipa + repwith
		}
	}
	return fipa[:di+1] + repwith + fipa[di+1:]
}

// file path after last dot insert
func fpaldi(fipa, repwith string) string {
	di := strings.LastIndex(fipa, ".")
	if di == -1 {
		return fipa + "." + repwith
	}
	return fipa[:di+1] + repwith + fipa[di+1:]
}

// file path after last slash insert
func fpalsi(fipa, repwith string) string {
	di := strings.LastIndexAny(fipa, "/\\")
	if di == -1 {
		return repwith + fipa
	}
	return fipa[:di+1] + repwith + fipa[di+1:]
}

// file path lastname previous dot add
func fidotpreadd(pa, add s) s {
	p1 := slia(pa, "/\\")
	p2 := sli(pa, ".")
	if p2 > p1 {
		return pa[:p2] + add + pa[p2:]
	}
	return pa + add
}

// file sha1
func fisha1(fp string) s {
	ff, ffe := os.OpenFile(fp, os.O_RDONLY, 0666)
	if ffe == nil {
		defer ff.Close()
		buf := make([]byte, 1024*1024)
		ed, _ := ff.Seek(0, os.SEEK_END)
		ff.Seek(0, os.SEEK_SET)
		s1 := sha1.New()
		for i := d0; i < ed; i += 1024 * 1024 {
			rdn := d(1024 * 1024)
			if ed-i < 1024*1024 {
				rdn = ed - i
			}
			n, ne := ff.Read(buf[:rdn])
			if ne != nil || d(n) != rdn {
				break
			}
			s1.Write(buf[:rdn])
		}
		return he(s1.Sum(nil))
	}
	return ""
}

// file sha256
func fisha256(fp string) s {
	ff, ffe := os.OpenFile(fp, os.O_RDONLY, 0666)
	if ffe == nil {
		defer ff.Close()
		buf := make([]byte, 1024*1024)
		ed, _ := ff.Seek(0, os.SEEK_END)
		ff.Seek(0, os.SEEK_SET)
		s256 := sha256.New()
		for i := d0; i < ed; i += 1024 * 1024 {
			rdn := d(1024 * 1024)
			if ed-i < 1024*1024 {
				rdn = ed - i
			}
			n, ne := ff.Read(buf[:rdn])
			if ne != nil || d(n) != rdn {
				break
			}
			s256.Write(buf[:rdn])
		}
		return he(s256.Sum(nil))
	}
	return ""
}

// file path dir get;
func fidi(filepath string) string {
	abspath := paa(filepath)
	i := strings.LastIndexAny(abspath, "/\\")
	if i != -1 {
		return abspath[:i+1]
	} else {
		return ""
	}
}

// file path std;
func fistd(path string) string {
	if path == "" {
		return ""
	}
	if strings.Index(path, "/../") != -1 || strings.Index(path, "/./") != -1 {
		path = paa(path)
	}
	re := regexp.MustCompile("[ ]*[/\\\\]+[ ]*")
	path = re.ReplaceAllString(path, "/")
	ls := strings.Split(path, "/")
	for i, l := range ls {
		if i == 0 {
			if len(l) == 2 && l[1] == ':' {
				ls[i] = strings.ToUpper(ls[i])
				continue
			}
		}
		ls[i] = fnstd(l)
	}
	return strings.Join(ls, "/")
}

// file name standardise
func finastd(fp string) string {
	i := strings.LastIndexAny(fp, "/\\")
	if i != -1 {
		return fp[:i+1] + fnstd(fp[i+1:])
	} else {
		return fnstd(fp)
	}
}

// file exist;
func fie(path string) bool {
	fi, err := os.Stat(path)
	if err == nil {
		if fi.IsDir() {
			return false
		} else {
			return true
		}
	} else {
		return false
	}
}

// file read all
func fir(pa s) z {
	ctt, _ := ioutil.ReadFile(pa)
	return ctt
}

// file write bytes or string all
func fiw(pa s, w any) error {
	dir := padi(pa)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	switch w.(type) {
	case string:
		return ioutil.WriteFile(pa, z(w.(s)), 0666)
	case []string:
		return ioutil.WriteFile(pa, z(sjoin(w.([]s), "\n")), 0666)
	case []byte:
		return ioutil.WriteFile(pa, w.(z), 0666)
	case byte:
		return ioutil.WriteFile(pa, []byte{w.(byte)}, 0666)
	case rune:
		rn := s([]rune{w.(rune)})
		return ioutil.WriteFile(pa, z(rn), 0666)
	case []rune:
		rn := s(w.([]rune))
		return ioutil.WriteFile(pa, z(rn), 0666)
	case int8:
		return ioutil.WriteFile(pa, []byte{byte(w.(int8))}, 0666)
	case int16:
		v := []byte{byte(w.(int16) >> 8), byte(w.(int16) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case int64:
		v := []byte{byte(w.(int16) >> 56), byte(w.(int16) >> 48), byte(w.(int16) >> 40), byte(w.(int16) >> 32), byte(w.(int16) >> 24), byte(w.(int16) >> 16), byte(w.(int16) >> 8), byte(w.(int16) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case uint16:
		v := []byte{byte(w.(uint16) >> 8), byte(w.(uint16) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case uint32:
		v := []byte{byte(w.(uint32) >> 24), byte(w.(uint32) >> 16), byte(w.(uint32) >> 8), byte(w.(uint32) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case uint64:
		v := []byte{byte(w.(uint64) >> 56), byte(w.(uint64) >> 48), byte(w.(uint64) >> 40), byte(w.(uint64) >> 32), byte(w.(uint64) >> 24), byte(w.(uint64) >> 16), byte(w.(uint64) >> 8), byte(w.(uint64) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case bool:
		if w.(bool) {
			return ioutil.WriteFile(pa, []byte{1}, 0666)
		} else {
			return ioutil.WriteFile(pa, []byte{0}, 0666)
		}
	case float32:
		u4 := math.Float32bits(w.(float32))
		v := []byte{byte(u4 >> 24), byte(u4 >> 16), byte(u4 >> 8), byte(u4 >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case float64:
		u8 := math.Float64bits(w.(float64))
		v := []byte{byte(u8 >> 56), byte(u8 >> 48), byte(u8 >> 40), byte(u8 >> 32), byte(u8 >> 24), byte(u8 >> 16), byte(u8 >> 8), byte(u8 >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	default:
		E("type error", tn(w), w)
	}
	return errors.New("save fail.")
}

// file name
func fina(fipath string) string {
	i := strings.LastIndexAny(fipath, "/\\")
	if i != -1 {
		return fipath[i+1:]
	} else {
		return fipath
	}
}

// path name
func pana(path string) string {
	path = strr(path, "/\\")
	i := strings.LastIndexAny(path, "/\\")
	if i != -1 {
		return path[i+1:]
	} else {
		return path
	}
}

// dir name
func dina(path string) string {
	path = strr(path, "/\\")
	i := strings.LastIndexAny(path, "/\\")
	if i != -1 {
		return path[i+1:]
	} else {
		return path
	}
}

// file write all
func fiwmap[A Sortable, B any](pa s, m map[A]B) error {
	dir := padi(pa)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	w := z{}
	buf := make(z, 0)
	for k, v := range m {
		var ka, va any = k, v
		kvz := z{}
		switch ka.(type) {
		case byte:
			kvz = append(kvz, ka.(byte))
		case uint16:
			kvz = append(kvz, u2z(ka.(u2), buf)...)
		case uint32:
			kvz = append(kvz, u4z(ka.(u4), buf)...)
		case uint64:
			kvz = append(kvz, uz(ka.(u), buf)...)
		case int8:
			kvz = append(kvz, byte(ka.(int8)))
		case int16:
			kvz = append(kvz, d2z(ka.(d2), buf)...)
		case int32:
			kvz = append(kvz, d4z(ka.(d4), buf)...)
		case int64:
			kvz = append(kvz, dz(ka.(d), buf)...)
		case int:
			kvz = append(kvz, Iz(ka.(I), buf)...)
		case uint:
			kvz = append(kvz, Uz(ka.(U), buf)...)
		case float64:
			kvz = append(kvz, fz(ka.(float64), buf)...)
		case float32:
			kvz = append(kvz, f4z(ka.(float32), buf)...)
		case bool:
			if ka.(bool) {
				kvz = append(kvz, 1)
			} else {
				kvz = append(kvz, 0)
			}
		case s:
			kvz = append(kvz, u4z(leu4(ka.(s)), buf)...)
			kvz = append(kvz, z(ka.(s))...)
		case z:
			kvz = append(kvz, u4z(leu4(ka.(z)), buf)...)
			kvz = append(kvz, z(ka.(z))...)
		default:
			E("type error", tn(ka), ka)
		}

		switch va.(type) {
		case byte:
			kvz = append(kvz, va.(byte))
		case uint16:
			kvz = append(kvz, u2z(va.(u2), buf)...)
		case uint32:
			kvz = append(kvz, u4z(va.(u4), buf)...)
		case uint64:
			kvz = append(kvz, uz(va.(u), buf)...)
		case int8:
			kvz = append(kvz, byte(va.(int8)))
		case int16:
			kvz = append(kvz, d2z(va.(d2), buf)...)
		case int32:
			kvz = append(kvz, d4z(va.(d4), buf)...)
		case int64:
			kvz = append(kvz, dz(va.(d), buf)...)
		case int:
			kvz = append(kvz, Iz(va.(I), buf)...)
		case uint:
			kvz = append(kvz, Uz(va.(U), buf)...)
		case float64:
			kvz = append(kvz, fz(va.(float64), buf)...)
		case float32:
			kvz = append(kvz, f4z(va.(float32), buf)...)
		case bool:
			if va.(bool) {
				kvz = append(kvz, 1)
			} else {
				kvz = append(kvz, 0)
			}
		case s:
			kvz = append(kvz, u4z(leu4(va.(s)), buf)...)
			kvz = append(kvz, z(va.(s))...)
		case z:
			kvz = append(kvz, u4z(leu4(va.(z)), buf)...)
			kvz = append(kvz, z(va.(z))...)
		default:
			E("type error", tn(va), va)
		}
		w = append(w, kvz...)
	}
	return ioutil.WriteFile(pa, enflate(w, 7, nil), 0666)
}

// file read all
func firmap[A Sortable, B any](pa s) (m map[A]B) {
	m = make(map[A]B, 0)
	ctt, _ := ioutil.ReadFile(pa)
	ctt = deflate(ctt, nil)
	var av A
	var bv B
	var a, b any = av, bv
	for i := 0; i < len(ctt); {
		var ky A
		v := reflect.ValueOf(&ky).Elem()
		switch a.(type) {
		case byte:
			v.SetUint(u(ctt[i]))
			i += 1
		case uint16:
			v.SetUint(u(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case uint32:
			v.SetUint(u(binary.BigEndian.Uint32(ctt[i : i+4])))
			i += 4
		case uint64:
			v.SetUint(u(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int8:
			v.SetInt(d(ctt[i]))
			i += 1
		case int16:
			v.SetInt(d(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case int32:
			v.SetInt(d(binary.BigEndian.Uint32(ctt[i : i+2])))
			i += 4
		case int64:
			v.SetInt(d(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int:
			v.SetInt(d(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case uint:
			v.SetUint(u(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case float64:
			v.SetFloat(f(math.Float64frombits(binary.BigEndian.Uint64(ctt[i : i+8]))))
			i += 8
		case float32:
			v.SetFloat(f(math.Float32frombits(binary.BigEndian.Uint32(ctt[i : i+4]))))
			i += 8
		case bool:
			if ctt[i] == 0 {
				v.SetBool(false)
			} else {
				v.SetBool(true)
			}
			i += 1
		case s:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			v.SetString(s(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		case z:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			v.SetBytes(zclo(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		default:
			E("type error", tn(a), a)
		}

		var ve B
		vv := reflect.ValueOf(&ve).Elem()
		i += 1 + I(ctt[0])
		switch b.(type) {
		case byte:
			vv.SetUint(u(ctt[i]))
			i += 1
		case uint16:
			vv.SetUint(u(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case uint32:
			vv.SetUint(u(binary.BigEndian.Uint32(ctt[i : i+4])))
			i += 4
		case uint64:
			vv.SetUint(u(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int8:
			vv.SetInt(d(ctt[i]))
			i += 1
		case int16:
			vv.SetInt(d(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case int32:
			vv.SetInt(d(binary.BigEndian.Uint32(ctt[i : i+2])))
			i += 4
		case int64:
			vv.SetInt(d(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int:
			vv.SetInt(d(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case uint:
			vv.SetUint(u(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case float64:
			vv.SetFloat(f(math.Float64frombits(binary.BigEndian.Uint64(ctt[i : i+8]))))
			i += 8
		case float32:
			vv.SetFloat(f(math.Float32frombits(binary.BigEndian.Uint32(ctt[i : i+4]))))
			i += 8
		case bool:
			if ctt[i] == 0 {
				vv.SetBool(false)
			} else {
				vv.SetBool(true)
			}
			i += 1
		case s:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			vv.SetString(s(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		case z:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			vv.SetBytes(zclo(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		default:
			E("type error", tn(b), b)
		}
		m[ky] = ve
	}
	return m
}

// file append
func fia(pa s, w z) (er error) {
	dir := padi(pa)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}

	ff, ffe := os.OpenFile(pa, os.O_RDWR|os.O_CREATE, 0666)
	if ffe == nil {
		ff.Seek(0, os.SEEK_END)
		_, er = ff.Write(w)
		er = ff.Close()
		return er
	} else {
		return ffe
	}
}

// file millisecond time
func fisec(pa string) int64 {
	st, ste := os.Stat(pa)
	if ste == nil {
		return st.ModTime().Unix()
	}
	return 0
}

// file millisecond time
func fims(pa string) int64 {
	st, ste := os.Stat(pa)
	if ste == nil {
		return st.ModTime().UnixMilli()
	}
	return 0
}

// open new file path must
func opennewf(path string) (of *os.File) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var er error
	of, er = os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0666)
	if er != nil {
		return nil
	}
	return of
}

// open file path must
func openf(path string) (of *os.File) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var er error
	of, er = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if er != nil {
		return nil
	}
	return of
}

// open file path must
func openfseekend(path string) (of *os.File) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var er error
	of, er = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if er != nil {
		return nil
	}
	of.Seek(0, os.SEEK_END)
	return of
}

// open new file path error
func opennewfe(path string) (of *os.File, er error) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		return nil, mke
	}
	return os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0666)
}

// open file path must
func openfe(path string) (of *os.File, er error) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		return nil, mke
	}
	return os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
}

func fsize(f *os.File) int64 {
	cur, seeke := f.Seek(0, os.SEEK_CUR)
	if seeke == nil {
		ed, seeke := f.Seek(0, os.SEEK_END)
		f.Seek(cur, os.SEEK_SET)
		if seeke == nil {
			return ed
		}
	}
	return -1
}

// file funcs
func fistat(fpa s) fs.FileInfo {
	st, ste := os.Stat(fpa)
	if ste == nil {
		return st
	}
	return nil
}

// file read at;
func firdat(path string, pos, rdn int64) (da []byte) {
	f := openf(path)
	bf := make([]byte, rdn)
	rn, rde := f.ReadAt(bf, pos)
	f.Close()
	if rde == nil {
		return bf[:rn]
	}
	return nil
}

// file write at:
func fiwrat(path string, pos int64, da []byte) (er error) {
	f := openf(path)
	_, er = f.WriteAt(da, pos)
	f.Close()
	return er
}

// file truncate to size
func fitrunc(path string, newsize int64) (er error) {
	f := openf(path)
	er = f.Truncate(newsize)
	f.Close()
	return er
}

// file size
func fisi(path string) (size int64) {
	st, ste := os.Stat(path)
	if ste == nil {
		return st.Size()
	}
	return 0
}

// make path all dir
func mkdi(dir string) error {
	return os.MkdirAll(dir, 0666)
}

// dir funcs;di=dir_path;
// is empty dir
func isemdi(dir string) bool {
	de, er := os.ReadDir(dir)
	if er == nil && len(de) == 0 {
		return true
	} else {
		return false
	}
}

// dir regex filter max mod time
func diflmamt(root, dir string, sre *regexp.Regexp) (mt time.Time) {
	if dir == "" {
		return mt
	}
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				dtr := diflmamt(root, dir+ent.Name(), sre)
				if dtr.After(mt) {
					mt = dtr
				}
			} else {
				fpa := dir + ent.Name()
				if sre.MatchString(fpa[len(root):]) {
					ft := fimt(dir + ent.Name())
					if ft.After(mt) {
						mt = ft
					}
				}
			}
		}
	}
	return mt
}

// dir filter with regex and mod time
func diflrxmt(dir string, aftti time.Time, sre *regexp.Regexp, allfile *[]string) error {
	if dir == "" {
		return nil
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				diflrxmt(dir+ent.Name(), aftti, sre, allfile)
			} else {
				fpa := dir + ent.Name()
				if sre.MatchString(fpa) {
					fmt := fimt(fpa)
					if aftti.Before(fmt) {
						*allfile = append(*allfile, dir+ent.Name())
					}
				}
			}
		}
	}
	return ene
}

// dir regex get files
func diflrx(root, dir string, sre *regexp.Regexp, allfile *[]string) error {
	if dir == "" {
		return nil
	}
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				diflrx(root, dir+ent.Name(), sre, allfile)
			} else {
				fpa := dir + ent.Name()
				if sre.MatchString(fpa[len(root):]) {
					*allfile = append(*allfile, dir+ent.Name())
				}
			}
		}
	}
	return ene
}

// dir star match get all file;
func diflword(root, dir string, searchword s, allfile *[]string) error {
	if dir == "" {
		return nil
	}
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				diflword(root, dir+ent.Name(), searchword, allfile)
			} else {
				fpa := dir + ent.Name()
				if sm(searchword, fpa[len(root):]) {
					*allfile = append(*allfile, dir+ent.Name())
				}
			}
		}
	}
	return ene
}

// dir filter regex get size and modtime;
func diflrxgetsimt(root, dir s, regex *regexp.Regexp, filepaths *[]string, fsizes, fmodsecs *[]int64) error {
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || 0x8000000 == ent.Type() {
				diflrxgetsimt(root, dir+ent.Name(), regex, filepaths, fsizes, fmodsecs)
			} else {
				fipa := dir + ent.Name()
				fipa = fipa[len(root):]
				if regex.MatchString(fipa) {
					info, infoe := ent.Info()
					if infoe == nil {
						*filepaths = append(*filepaths, dir+ent.Name())
						*fsizes = append(*fsizes, info.Size())
						*fmodsecs = append(*fmodsecs, info.ModTime().Unix())
					}
				}
			}
		}
	}
	return ene
}

// dir filter star match get all filename size modtime;;
func diflsmgetsimt(root, dir s, sme s, filepaths *[]string, fsizes, fmodsecs *[]int64) error {
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || 0x8000000 == ent.Type() {
				diflsmgetsimt(root, dir+ent.Name(), sme, filepaths, fsizes, fmodsecs)
			} else {
				fipa := dir + ent.Name()
				fipa = fipa[len(root):]
				if sm(sme, fipa) {
					info, infoe := ent.Info()
					if infoe == nil {
						*filepaths = append(*filepaths, dir+ent.Name())
						*fsizes = append(*fsizes, info.Size())
						*fmodsecs = append(*fmodsecs, info.ModTime().Unix())
					}
				}
			}
		}
	}
	return ene
}

// func distd(path string) string {
// 	path += "/"
// 	return regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, PS)
// }

// dir standardnise
func distd(path string) string {
	if path == "" {
		return ""
	}
	if path == "." || path == "./" || path == ".\\" {
		path, _ = os.Getwd()
	} else if path == ".." || path == "../" || path == "..\\" {
		workdir, _ := os.Getwd()
		path = workdir[:strings.LastIndexAny(workdir, "/\\")]
	}
	if strings.Index(path, "/../") != -1 || strings.Index(path, "/./") != -1 {
		path = paa(path)
	}
	re := regexp.MustCompile("[ ]*[/\\\\]+[ ]*")
	path = re.ReplaceAllString(path, "/")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	ls := strings.Split(path, "/")
	for i, l := range ls {
		if i == 0 {
			if len(l) == 2 && l[1] == ':' {
				ls[i] = strings.ToUpper(ls[i])
				continue
			}
		}
		ls[i] = fnstd(l)
	}
	return strings.Join(ls, "/")
}

func dird(path string) []fs.DirEntry {
	des, _ := os.ReadDir(path)
	return des
}

// current work dir
func dicur() string {
	appdir, _ := os.Getwd()
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

// dir parent dir
func dipa(dipath string) (pa string) {
	if dipath == "" {
		dipath = dicur()
	}
	sepi := slia(dipath, "/\\")
	if sepi != -1 {
		return dipath[:sepi+1]
	} else {
		return ""
	}
}

// dir current name
func dicn() string {
	appdir, _ := os.Getwd()
	appdir = strings.Replace(appdir, "\\", "/", -1)
	appdir = str(appdir, "/\\")
	p := strings.LastIndex(appdir, "/")
	if p != -1 {
		return appdir[p+1:]
	} else {
		return "empty_current_name"
	}
}

// dir func all dir
func dialldi(dipa s, dof func(path string, islink bool, di fs.DirEntry) error) error {
	dipa = distd(dipa)
	dis, _ := os.ReadDir(dipa)
	for _, di := range dis {
		if di.IsDir() {
			dorl := dof(dipa+di.Name()+"/", di.Type()&os.ModeSymlink != 0, di)
			if dorl != nil {
				return dorl
			}
			dirl := dialldi(dipa+di.Name()+"/", dof)
			if dirl != nil {
				return dirl
			}
		}
	}
	return nil
}

// dir func all file
func diallfi(dipa s, dof func(path string, islink bool, di fs.DirEntry) error) error {
	dipa = distd(dipa)
	dis, _ := os.ReadDir(dipa)
	for _, di := range dis {
		if di.IsDir() {
			dirl := diallfi(dipa+di.Name()+"/", dof)
			if dirl != nil {
				return dirl
			}
		} else {
			dorl := dof(dipa+di.Name(), di.Type()&os.ModeSymlink != 0, di)
			if dorl != nil {
				return dorl
			}
		}
	}
	return nil
}

func diall(dipa s, dof func(path string, isdir, islink bool, di fs.DirEntry) error) error {
	dipa = distd(dipa)
	dis, _ := os.ReadDir(dipa)
	for _, di := range dis {
		if di.IsDir() {
			dorl := dof(dipa+di.Name()+"/", true, di.Type()&os.ModeSymlink != 0, di)
			if dorl != nil {
				return dorl
			}
			dirl := diall(dipa+di.Name()+"/", dof)
			if dirl != nil {
				return dirl
			}
		} else {
			dorl := dof(dipa+di.Name(), false, di.Type()&os.ModeSymlink != 0, di)
			if dorl != nil {
				return dorl
			}
		}
	}
	return nil
}

func diaf(dipa s) (af []string) {
	diallfi(dipa, func(path string, islink bool, di fs.DirEntry) error {
		af = append(af, path)
		return nil
	})
	return af
}

// dir exist;
func die(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	} else {
		return fi.IsDir()
	}
}

// dir sub dirs
func disbd(dir string) (subdir []string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() {
				subdir = append(subdir, dir+ent.Name()+"/")
			} else {
				if 0x8000000 == ent.Type() {
					if die(dir + ent.Name() + "/") {
						subdir = append(subdir, dir+ent.Name()+"/")
					}
				}
			}
		}
	} else {
		dpr(ene)
	}
	return subdir
}

// dir file names
func DirFileNames(dir string) (subfile []string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if !ent.IsDir() == false {
				if 0x8000000 == ent.Type() {
					if fie(dir + ent.Name()) {
						subfile = append(subfile, dir+ent.Name())
					}
				} else {
					subfile = append(subfile, dir+ent.Name())
				}
			}
		}
	}
	return subfile
}

// dir all names
func DirNames(dir string) (subname []string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if !ent.IsDir() {
				if 0x8000000 == ent.Type() {
					if fie(dir + ent.Name()) {
						subname = append(subname, dir+ent.Name())
					} else {
						subname = append(subname, dir+ent.Name()+"/")
					}
				} else {
					subname = append(subname, dir+ent.Name())
				}
			} else {
				subname = append(subname, dir+ent.Name()+"/")
			}
		}
	}
	return subname
}

// dir files
func DirChildFilePaths(dir string, files *[]string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if !ent.IsDir() == false {
				if 0x8000000 == ent.Type() {
					if fie(dir + ent.Name()) {
						*files = append(*files, dir+ent.Name())
					}
				} else {
					DirChildFilePaths(dir+ent.Name(), files)
				}
			}
		}
	}
}

// dir node find file;
func dinff(dir s, name, rootname string) (fullpath s) {
	if dir == "" || dir == "." {
		dir = dicur()
	}
	if dir == "/" && runtime.GOOS == "windows" {
		cu := dicur()
		dir = cu[:sia(cu, "\\/")+1]
	}
	dinas := srs(dir, "[/\\\\]+")
	rtdir := ""
	for i := len(dinas); i >= 0; i -= 1 {
		if fie(sjoin(dinas[:i], "/") + "/" + name) {
			return sjoin(dinas[:i], "/") + "/" + name
		}
		if rootname != "" && rootname == dinas[i-1] {
			rtdir = sjoin(dinas[:i], "/") + "/"
			break
		}
	}
	dpr("rtdir", rtdir, "name", name)
	filepath.Walk(rtdir, func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// dir node find ;
func dinrf(dir s, namerx, rootname string) (fullpath s) {
	if dir == "" || dir == "." {
		dir = dicur()
	}
	if dir == "/" && runtime.GOOS == "windows" {
		cu := dicur()
		dir = cu[:sia(cu, "\\/")+1]
	}
	namere, er := regexp.Compile(namerx)
	if er != nil {
		return ""
	}
	dinas := srs(dir, "[/\\\\]+")
	for i := len(dinas) - 1; i >= 0; i -= 1 {
		fps := DirFileNames(sjoin(dinas[:i], "/") + "/")
		for _, fp := range fps {
			if namere.MatchString(fp) {
				return fp
			}
		}
		if rootname != "" && rootname == dinas[i] {
			break
		}
	}
	filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if namere.MatchString(path) {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// dir env find name;
func diefn(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]")
		for _, pa := range pals {
			if pae(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// env filter with regex;
func envflrx(namerx string) (fullpath s) {
	namere, er := regexp.Compile(namerx)
	if er != nil {
		return ""
	}
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]")
		for _, pa := range pals {
			fps := DirFileNames(pa)
			for _, fp := range fps {
				if namere.MatchString(fp) {
					return fp
				}
			}
		}
	}
	es = es[:0]
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if namere.MatchString(path) {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// env find file;
func envflword(name string) (fullpath s) {
	es := os.Environ()
	ss := srs(dicur(), "[/\\\\]+")
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := srs(aa, "[:;]")
		for _, pa := range pals {
			if fie(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

func fr(v any, pos int) (unichar rune, newppos int) {
	return FirstRune(v, pos)
}

// first unicode rune
func FirstRune(v any, pos int) (unichar rune, newppos int) {
	var data []byte
	switch v.(type) {
	case string:
		data = []byte(v.(string))
	case []byte:
		data = v.([]byte)
	default:
		panic("input data should be utf8 text")
	}
	utf8_byte_mask := int32(0x3f)
	datai := pos
	unicharoplen := 0
	for datai < len(data) {
		lead := data[datai]
		// 0xxxxxxx -> U+0000..U+007F
		if lead < 0x80 {
			unichar = int32(lead)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, pos + unicharoplen
		} else if (lead-0xC0) < 0x20 && pos+1 < len(data) && (data[pos+1]&0xc0) == 0x80 {
			// 110xxxxx -> U+0080..U+07FF
			unichar = ((int32(lead) & ^int32(0xC0)) << 6) | (int32(data[pos+1]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, pos + unicharoplen
		} else if (lead-0xE0) < 0x10 && pos+2 < len(data) && (data[pos+1]&0xc0) == 0x80 && (data[pos+2]&0xc0) == 0x80 {
			// 1110xxxx -> U+0800-U+FFFF
			unichar = ((int32(lead) & ^int32(0xE0)) << 12) | ((int32(data[pos+1]) & utf8_byte_mask) << 6) | (int32(data[pos+2]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, pos + unicharoplen
		} else if (lead-0xF0) < 0x08 && pos+3 < len(data) && (data[pos+1]&0xc0) == 0x80 && (data[pos+2]&0xc0) == 0x80 && (data[pos+3]&0xc0) == 0x80 {
			// 11110xxx -> U+10000..U+10FFFF
			unichar = ((int32(lead) & ^int32(0xF0)) << 18) | ((int32(data[pos+1]) & utf8_byte_mask) << 12) | ((int32(data[pos+2]) & utf8_byte_mask) << 6) | (int32(data[pos+3]) & utf8_byte_mask)
			unicharoplen = 4
			return unichar, pos + unicharoplen
		} else {
			// 10xxxxxx or 11111xxx -> invalid
			datai += 1
			return 0, 0
		}
	}
	return 0, 0
}

// bytes first unicode rune
func zfu(data []byte) (unichar rune, unicharoplen int) {
	utf8_byte_mask := int32(0x3f)
	datai := 0
	for datai < len(data) {
		lead := data[datai]
		// 0xxxxxxx -> U+0000..U+007F
		if lead < 0x80 {
			unichar = int32(lead)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xC0) < 0x20 && len(data) >= 2 && (data[1]&0xc0) == 0x80 {
			// 110xxxxx -> U+0080..U+07FF
			unichar = ((int32(lead) & ^int32(0xC0)) << 6) | (int32(data[1]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xE0) < 0x10 && len(data) >= 3 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 {
			// 1110xxxx -> U+0800-U+FFFF
			unichar = ((int32(lead) & ^int32(0xE0)) << 12) | ((int32(data[1]) & utf8_byte_mask) << 6) | (int32(data[2]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xF0) < 0x08 && len(data) >= 4 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 && (data[3]&0xc0) == 0x80 {
			// 11110xxx -> U+10000..U+10FFFF
			unichar = ((int32(lead) & ^int32(0xF0)) << 18) | ((int32(data[1]) & utf8_byte_mask) << 12) | ((int32(data[2]) & utf8_byte_mask) << 6) | (int32(data[3]) & utf8_byte_mask)
			unicharoplen = 4
			return unichar, unicharoplen
		} else {
			// 10xxxxxx or 11111xxx -> invalid
			datai += 1
			return 0, 0
		}
	}
	return 0, 0
}

// string first unicode rune
func sfu(data s) (unichar rune, unicharoplen int) {
	utf8_byte_mask := int32(0x3f)
	datai := 0
	for datai < len(data) {
		lead := data[datai]
		// 0xxxxxxx -> U+0000..U+007F
		if lead < 0x80 {
			unichar = int32(lead)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xC0) < 0x20 && len(data) >= 2 && (data[1]&0xc0) == 0x80 {
			// 110xxxxx -> U+0080..U+07FF
			unichar = ((int32(lead) & ^int32(0xC0)) << 6) | (int32(data[1]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xE0) < 0x10 && len(data) >= 3 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 {
			// 1110xxxx -> U+0800-U+FFFF
			unichar = ((int32(lead) & ^int32(0xE0)) << 12) | ((int32(data[1]) & utf8_byte_mask) << 6) | (int32(data[2]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xF0) < 0x08 && len(data) >= 4 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 && (data[3]&0xc0) == 0x80 {
			// 11110xxx -> U+10000..U+10FFFF
			unichar = ((int32(lead) & ^int32(0xF0)) << 18) | ((int32(data[1]) & utf8_byte_mask) << 12) | ((int32(data[2]) & utf8_byte_mask) << 6) | (int32(data[3]) & utf8_byte_mask)
			unicharoplen = 4
			return unichar, unicharoplen
		} else {
			// 10xxxxxx or 11111xxx -> invalid
			datai += 1
			return 0, 0
		}
	}
	return 0, 0
}

// etymon map
var etymonm *bytemap[int16]

// load etymon map
func loadetymonm() *bytemap[int16] {
	if etymonm == nil {
		etymonm = newbytemap[int16]()
		pa := envflfi("walog_wdm_etymons.txt")
		ctt := fir(pa)
		lis := strings.Split(string(ctt), "\n")
		for _, li := range lis {
			li = strings.Trim(li, " \r\n\t ")
			if li == "" {
				continue
			}
			tbs := ssp(li, "\t")
			if len(tbs) == 1 {
				etymonm.Put([]byte(tbs[0]), 0)
			} else {
				etymonm.Put([]byte(tbs[0]), sd2(tbs[1]))
			}
		}
	}
	return etymonm
}

// word map
var wordm *bytemap[string]

func loadwordm() *bytemap[string] {
	if wordm == nil {
		wordm = newbytemap[string]()
		words := deflate(wordsz, nil)
		lis := strings.Split(string(words), "\n")
		for _, li := range lis {
			li = strings.Trim(li, " \r\n\t ")
			if li == "" {
				continue
			}
			tbs := ssp(li, "\t")
			if len(tbs) == 1 {
				wordm.Put([]byte(tbs[0]), "")
			} else {
				wordm.Put([]byte(tbs[0]), tbs[1])
			}
		}
	}
	return wordm
}

// text split to word chain;nil have error;
func txt2wdls(text []byte) (wds []z) {
	i := 0
	for i < len(text) {
		pit := wordm.Prematch(text[i:])
		curks := []s{}
		for pit.Next() {
			k := pit.Key()
			curks = append(curks, s(k))
		}
		if len(curks) > 0 {
			curk := curks[rand.Intn(len(curks))]
			wds = append(wds, z(curk))
			i += len(curk)
		} else {
			uc, ucl := zfu(text[i:])
			if ucl > 0 {
				wds = append(wds, z(s([]rune{uc})))
				i += ucl
			} else {
				return nil
			}
		}
	}
	return wds
}

// text to word map
func txt2wordm(text string) (oa map[s]bool) {
	if wordm == nil {
		loadwordm()
	}
	bEnLeterLowUpperSep := false
	rl := make(map[string]bool, 0)
	txtls := cnenptsre.Split(text, -1)
	for _, txt := range txtls {
		txtu := []rune(txt)
		tseg := []rune{}
		preid := -1
		for ti := 0; ti < len(txtu); ti += 1 {
			u := txtu[ti]
			if u == '\x00' {
				continue
			}
			if u == '-' {
				if len(tseg) > 0 {
					dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
					tseg = tseg[:0]
				}
				if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
					if ti-1 >= 0 && unicode.IsNumber(txtu[ti-1]) {

					} else {
						preid = 1
						tseg = append(tseg, u)
					}
				}
			} else if u == '.' {
				if preid == 1 {
					if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
						tseg = append(tseg, u)
					} else {
						if len(tseg) > 0 {
							dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
							tseg = tseg[:0]
						}
					}
				} else {
					if len(tseg) > 0 {
						dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
			} else if unicode.IsNumber(u) {
				if preid != 1 {
					if len(tseg) > 0 {
						dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 1
				tseg = append(tseg, u)
			} else if unicode.IsLower(u) || unicode.IsUpper(u) {
				if preid != 2 {
					if len(tseg) > 0 {
						dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 2
				tseg = append(tseg, u)
				if len(tseg) == 1 {
					if unicode.IsUpper(u) {
						hasnum := false
						var ti2 int
						for ti2 = ti + 1; ti2 < len(txtu); {
							if unicode.IsUpper(txtu[ti2]) {
								ti2 += 1
							} else if unicode.IsNumber(txtu[ti2]) {
								ti2 += 1
								hasnum = true
							} else {
								break
							}
						}
						if hasnum {
							if ti2 == len(txtu) || ti2 < len(txtu) && !unicode.IsLower(txtu[ti2]) {
								tseg = append(tseg, txtu[ti+1:ti2]...)
								rl[string(tseg)] = true
								tseg = tseg[:0]
								ti = ti2
							}
						}
					}
				}
			} else {
				if preid != 3 {
					if len(tseg) > 0 {
						dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 3
				tseg = append(tseg, u)
			}
		}
		if len(tseg) > 0 {
			dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
		}
	}
	return rl
}

// deal combi word seporate;
func dealcombiwords(tid int, tseg []rune, rl map[string]bool, bEnLeterLowUpperSep bool) error {
	switch tid {
	case 1:
		rl[string(tseg)] = true
	case 2:
		//大写开头词，连续大写词分离，第一个是连续小写词分离
		i := 0
		baddwordd := false
	doagain:
		for i < len(tseg) && bEnLeterLowUpperSep {
			if i == 0 {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					rl[strings.ToLower(string(kk))] = true
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						rl[strings.ToLower(string(kk[:len(kk)-1]))] = true
						baddwordd = true
						i -= 1
					} else {
						rl[strings.ToLower(string(kk))] = true
						baddwordd = true
					}
					goto doagain
				}
			} else {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					rl[strings.ToLower(string(kk))] = true
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						rl[strings.ToLower(string(kk[:len(kk)-1]))] = true
						baddwordd = true
						i -= 1
					} else {
						rl[strings.ToLower(string(kk))] = true
						baddwordd = true
					}
					goto doagain
				}
			}
		}
		if baddwordd == false {
			if len(tseg) <= 256 {
				rl[strings.ToLower(string(tseg))] = true
			} else {
				rl[strings.ToLower(string(tseg))[:256]] = true
			}
		}
	case 3:
		text := []byte(string(tseg))
		i := 0
		for i < len(text) {
			pit := wordm.Prematch(text[i:])
			curks := []s{}
			for pit.Next() {
				k := pit.Key()
				curks = append(curks, s(k))
			}
			if len(curks) > 0 {
				curk := curks[rand.Intn(len(curks))]
				rl[string(curk)] = true
				i += len(curk)
			} else {
				uc, ucl := zfu(text[i:])
				if ucl > 0 {
					rl[s([]rune{uc})] = true
					i += ucl
				} else {
					return e("text s ot utf8 charset")
				}
			}
		}
	}
	return nil
}

// indexer algorthm
type Indexer[T any] interface {
	Get(key s) Idser                                //Get key Idser
	Getc(key s, val f) Idser                        //Get key value combine key Idser
	GetRng(key s, min float64, max float64) []Idser //Get key value range combine key Idser
	GetOr(key ...s) Idser                           //Get keys or Idser
	NewIter() Iter[T]
}

// Idser can append prefind nextfind
type Idser interface {
	Append(id uint64) error
	SeekFront() bool
	SeekEnd() bool
	Prefind(id uint64) uint64
	Nextfind(id uint64) uint64
}

func index[T any](ir Indexer[T], id uint64, words ...string) (er error) {
	for _, wd := range words {
		eqp := si(wd, "=")
		if eqp != -1 {
			w := wd[:eqp]
			v := wd[eqp+1:]
			er = ir.Get(w).Append(id)
			if er != nil {
				break
			}
			er = ir.Get(v).Append(id)
			if er != nil {
				break
			}
			er = ir.Getc(w, sf(v)).Append(id)
			if er != nil {
				break
			}
		} else {
			er = ir.Get(wd).Append(id)
			if er != nil {
				break
			}
		}
	}
	return er
}

type Iter[T any] interface {
	AddAnd(...Idser) bool
	AddNot(...Idser) bool
	Next() bool
	Key() s
	Value() T
}

func indexfind[T any](ir Indexer[T], words ...string) (it Iter[T]) {
	/*
		支持：
			dd ee dd qq|ww -word3 a>7 b<9 4>d 99<tt 3<c<9 -33>e>22
	*/
	it = ir.NewIter()
	for _, wd := range words {
		if len(wd) > 0 {
			var kna, vmax, vmin string
			if wd[0] == '-' {
				wd = wd[1:]
				if strings.Index(wd, "<") != -1 {
					cs := strings.Split(wd, "<")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[0]
						kna = cs[1]
						vmax = cs[2]
					}
					it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, ">") != -1 {
					cs := strings.Split(wd, ">")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
						} else {
							kna = cs[1]
							vmax = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[2]
						kna = cs[1]
						vmax = cs[0]
					}
					it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, "=") != -1 {
					cs := strings.Split(wd, "=")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
							vmax = cs[0]
						}
						it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
					} else if len(cs) == 3 {
						if cs[1] == "" {
							if isns(cs[2]) {
								kna = cs[0]
								vmin = cs[2]
								vmax = cs[2]
							} else {
								kna = cs[2]
								vmin = cs[0]
								vmax = cs[0]
							}
							it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
						}
					}
				} else if strings.Index(wd, "|") != -1 {
					cs := strings.Split(wd, "|")
					it.AddNot(ir.GetOr(cs...))
				} else {
					it.AddNot(ir.Get(wd))
				}
			} else {
				if strings.Index(wd, "<") != -1 {
					cs := strings.Split(wd, "<")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[0]
						kna = cs[1]
						vmax = cs[2]
					}
					it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, ">") != -1 {
					cs := strings.Split(wd, ">")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
						} else {
							kna = cs[1]
							vmax = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[2]
						kna = cs[1]
						vmax = cs[0]
					}
					it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, "=") != -1 {
					cs := strings.Split(wd, "=")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
							vmax = cs[0]
						}
						it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
					} else if len(cs) == 3 {
						if cs[1] == "" {
							if isns(cs[2]) {
								kna = cs[0]
								vmin = cs[2]
								vmax = cs[2]
							} else {
								kna = cs[2]
								vmin = cs[0]
								vmax = cs[0]
							}
							it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
						}
					}
				} else if strings.Index(wd, "|") != -1 {
					cs := strings.Split(wd, "|")
					it.AddAnd(ir.GetOr(cs...))
				} else {
					it.AddAnd(ir.Get(wd))
				}
			}
		}
	}
	return it
}

// any to hex
func he(a any) string {
	switch v := a.(type) {
	case int8:
		return fmt.Sprintf("%x", uint8(v))
	case int16:
		return fmt.Sprintf("%x", uint16(v))
	case int32:
		return fmt.Sprintf("%x", uint32(v))
	case int64:
		return fmt.Sprintf("%x", uint64(v))
	case int:
		return fmt.Sprintf("%x", uint(v))
	case uint8, uint16, uint32, uint64, uint:
		return fmt.Sprintf("%x", v)
	case float64:
		return fmt.Sprintf("%x", math.Float64bits(v))
	case float32:
		return fmt.Sprintf("%x", math.Float32bits(v))
	case s:
		return hex.EncodeToString(z(v))
	case z:
		return hex.EncodeToString(z(v))
	default:
		E("uknown type:", tn(v))
	}
	return ""
}

// os.args have
func agh(a s) bool {
	for i := 1; i < len(os.Args); i += 1 {
		if os.Args[i] == a || os.Args[i] == "-"+a || os.Args[i] == "--"+a {
			return true
		}
	}
	return false
}

// os.args key= value
func agv(k s) s {
	for i := 1; i < len(os.Args); i += 1 {
		if shp(os.Args[i], k+"=") {
			return os.Args[i][len(k+"="):]
		}
	}
	return ""
}

// os.args key= all value
func agvs(k s) (av []s) {
	for i := 1; i < len(os.Args); i += 1 {
		if shp(os.Args[i], k+"=") {
			av = append(av, os.Args[i][len(k+"="):])
		}
	}
	return av
}

// author:wlb github/runsys email:iwlb@outlook.com create at:20250620T151011
// binary tree implement.
type btree[T any] struct {
	v     T
	left  *btree[T]
	right *btree[T]
}

func (bt *btree[T]) put(acmp func(a, b T) int, v T) bool {
	cur := bt
	for {
		cmprl := acmp(cur.v, v)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				cur.right = &btree[T]{v: v}
				return true
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				cur.left = &btree[T]{v: v}
				return true
			}
		} else {
			cur.v = v
			return true
		}
	}
	return false
}

func (bt *btree[T]) get(acmp func(a, b T) int, fd T) (nd *btree[T]) {
	if bt == nil {
		return nd
	}
	cur := bt
	for {
		cmprl := acmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				return nd
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				return nd
			}
		} else {
			return cur
		}
	}
	return nd
}

// return new root node;
func (bt *btree[T]) del(acmp func(a, b T) int, fd T) (rt *btree[T]) {
	if bt == nil {
		return nil
	}
	var cpl, cpr *btree[T]
	cur := bt
	for {
		cmprl := acmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cpl = nil
				cpr = cur
				cur = cur.right
			} else {
				return bt
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cpl = cur
				cpr = nil
				cur = cur.left
			} else {
				return bt
			}
		} else {
			if cur.left == nil && cur.right != nil {
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return cur.right
				}
			} else if cur.left != nil && cur.right == nil {
				if cpl != nil {
					cpl.left = cur.left
				} else if cpr != nil {
					cpr.right = cur.left
				} else {
					return cur.left
				}
			} else if cur.left == nil && cur.right == nil {
				if cpl != nil {
					cpl.left = nil
				} else if cpr != nil {
					cpr.right = nil
				} else {
					return nil
				}
			} else {
				cu := cur.left
				for cu.right != nil {
					cu = cu.right
				}
				cu.right = cur.right.left
				cur.right.left = cur.left
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return cur.right
				}
			}
			return bt
		}
	}
	return bt
}

type btiter[T any] struct {
	bc   []*btree[T] //btree chain
	cur  *btree[T]
	fd   T
	acmp func(a, b T) int
}

func newbtiter[T any](bc []*btree[T], fd T, acmp func(a, b T) int) (bi *btiter[T]) {
	bi = &btiter[T]{bc: bc, fd: fd, acmp: acmp}
	return bi
}

func (bi *btiter[T]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.acmp(bi.bc[len(bi.bc)-1].v, bi.fd) < 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].right == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].right != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].right
		bi.bc = append(bi.bc, cu)
		for cu.left != nil {
			bi.bc = append(bi.bc, cu.left)
			cu = cu.left
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btiter[T]) key() (v *btree[T]) {
	return bi.cur
}

// if fd==root btiterator all;
func (bt *btree[T]) newiter(acmp func(a, b T) int, fd T) (bi *btiter[T]) {
	cur := bt
	for cur != nil {
		cr := acmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				break
			}
		} else {
			break
		}
	}
	cu := cur
	bc := []*btree[T]{}
	bc = append(bc, cu)
	for cu.left != nil {
		bc = append(bc, cu.left)
		cu = cu.left
	}
	return newbtiter(bc, fd, acmp)
}

// btree back iterrator
type btbiter[T any] struct {
	bc   []*btree[T] //btree chain
	cur  *btree[T]
	fd   T
	acmp func(a, b T) int
}

func newbtbiter[T any](bc []*btree[T], fd T, acmp func(a, b T) int) (bi *btbiter[T]) {
	bi = &btbiter[T]{bc: bc, fd: fd, acmp: acmp}
	return bi
}

func (bi *btbiter[T]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.acmp(bi.bc[len(bi.bc)-1].v, bi.fd) > 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].left == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].left != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].left
		bi.bc = append(bi.bc, cu)
		for cu.right != nil {
			bi.bc = append(bi.bc, cu.right)
			cu = cu.right
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btbiter[T]) key() (v *btree[T]) {
	return bi.cur
}

// back iter
func (bt *btree[T]) newbiter(acmp func(a, b T) int, fd T) (bi *btbiter[T]) {
	cur := bt
	bc := []*btree[T]{}
	bc = append(bc, cur)
	for cur != nil {
		cr := acmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
				bc = append(bc, cur)
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
				bc = append(bc, cur)
			} else {
				break
			}
		} else {
			break
		}
	}
	return newbtbiter(bc, fd, acmp)
}

// btree key value implement.
type btkv[T, D any] struct {
	v     T
	d     D
	left  *btkv[T, D]
	right *btkv[T, D]
}

func (bt *btkv[T, D]) put(acmp func(a, b T) int, key T, val D) bool {
	cur := bt
	for {
		cmprl := acmp(cur.v, key)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				cur.right = &btkv[T, D]{v: key, d: val}
				return true
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				cur.left = &btkv[T, D]{v: key, d: val}
				return true
			}
		} else {
			cur.v = key
			cur.d = val
			return true
		}
	}
	return false
}
func (bt *btkv[T, D]) mget(acmp func(a, b T) int, fd T) (d D) { //must get
	val, _ := bt.get(acmp, fd)
	return val
}
func (bt *btkv[T, D]) get(acmp func(a, b T) int, fd T) (d D, ok bool) {
	if bt == nil {
		return d, false
	}
	cur := bt
	for {
		cmprl := acmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				return d, false
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				return d, false
			}
		} else {
			return cur.d, true
		}
	}
	return d, false
}

// return new root node;
func (bt *btkv[T, D]) del(acmp func(a, b T) int, fd T) (rl bool) {
	if bt == nil {
		return false
	}
	var cpl, cpr *btkv[T, D]
	cur := bt
	for {
		cmprl := acmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cpl = nil
				cpr = cur
				cur = cur.right
			} else {
				return false
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cpl = cur
				cpr = nil
				cur = cur.left
			} else {
				return false
			}
		} else {
			if cur.left == nil && cur.right != nil {
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return false
				}
			} else if cur.left != nil && cur.right == nil {
				if cpl != nil {
					cpl.left = cur.left
				} else if cpr != nil {
					cpr.right = cur.left
				} else {
					return false
				}
			} else if cur.left == nil && cur.right == nil {
				if cpl != nil {
					cpl.left = nil
				} else if cpr != nil {
					cpr.right = nil
				} else {
					return false
				}
			} else {
				cu := cur.left
				for cu.right != nil {
					cu = cu.right
				}
				cu.right = cur.right.left
				cur.right.left = cur.left
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return true
				}
			}
			return false
		}
	}
	return false
}

type btkviter[T, D any] struct {
	bc   []*btkv[T, D] //btkv chain
	cur  *btkv[T, D]
	fd   T
	acmp func(a, b T) int
}

func newbtkviter[T, D any](bc []*btkv[T, D], fd T, acmp func(a, b T) int) (bi *btkviter[T, D]) {
	bi = &btkviter[T, D]{bc: bc, fd: fd, acmp: acmp}
	return bi
}

func (bi *btkviter[T, D]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.acmp(bi.bc[len(bi.bc)-1].v, bi.fd) < 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].right == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].right != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].right
		bi.bc = append(bi.bc, cu)
		for cu.left != nil {
			bi.bc = append(bi.bc, cu.left)
			cu = cu.left
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btkviter[T, D]) key() (t T) {
	return bi.cur.v
}

func (bi *btkviter[T, D]) val() (d D) {
	return bi.cur.d
}

// if fd==root btkviterator all;
func (bt *btkv[T, D]) newiter(acmp func(a, b T) int, fd T) (bi *btkviter[T, D]) {
	cur := bt
	for cur != nil {
		cr := acmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				break
			}
		} else {
			break
		}
	}
	cu := cur
	bc := []*btkv[T, D]{}
	bc = append(bc, cu)
	for cu.left != nil {
		bc = append(bc, cu.left)
		cu = cu.left
	}
	return newbtkviter(bc, fd, acmp)
}

// btkv back iterrator
type btkvbiter[T, D any] struct {
	bc   []*btkv[T, D] //btkv chain
	cur  *btkv[T, D]
	fd   T
	acmp func(a, b T) int
}

func newbtkvbiter[T, D any](bc []*btkv[T, D], fd T, acmp func(a, b T) int) (bi *btkvbiter[T, D]) {
	bi = &btkvbiter[T, D]{bc: bc, fd: fd, acmp: acmp}
	return bi
}

func (bi *btkvbiter[T, D]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.acmp(bi.bc[len(bi.bc)-1].v, bi.fd) > 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].left == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].left != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].left
		bi.bc = append(bi.bc, cu)
		for cu.right != nil {
			bi.bc = append(bi.bc, cu.right)
			cu = cu.right
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btkvbiter[T, D]) key() (t T) {
	return bi.cur.v
}
func (bi *btkvbiter[T, D]) val() (d D) {
	return bi.cur.d
}

// back iter
func (bt *btkv[T, D]) newbiter(acmp func(a, b T) int, fd T) (bi *btkvbiter[T, D]) {
	cur := bt
	bc := []*btkv[T, D]{}
	bc = append(bc, cur)
	for cur != nil {
		cr := acmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
				bc = append(bc, cur)
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
				bc = append(bc, cur)
			} else {
				break
			}
		} else {
			break
		}
	}
	return newbtkvbiter(bc, fd, acmp)
}

//btree key value end

func g0(as ...any) (r any) {
	return as[0]
}
func g1(as ...any) (r any) {
	return as[1]
}
func g2(as ...any) (r any) {
	return as[2]
}
func g3(as ...any) (r any) {
	return as[3]
}

func g4(as ...any) (r any) {
	return as[4]
}
func g5(as ...any) (r any) {
	return as[5]
}

func g0s(as ...any) (r s) {
	return as[0].(s)
}
func g1s(as ...any) (r s) {
	return as[1].(s)
}
func g2s(as ...any) (r s) {
	return as[2].(s)
}
func g3s(as ...any) (r s) {
	return as[3].(s)
}

func g4s(as ...any) (r s) {
	return as[4].(s)
}
func g5s(as ...any) (r s) {
	return as[5].(s)
}

func g0z(as ...any) (r z) {
	return as[0].(z)
}
func g1z(as ...any) (r z) {
	return as[1].(z)
}
func g2z(as ...any) (r z) {
	return as[2].(z)
}
func g3z(as ...any) (r z) {
	return as[3].(z)
}

func g4z(as ...any) (r z) {
	return as[4].(z)
}
func g5z(as ...any) (r z) {
	return as[5].(z)
}

func g0I(as ...any) (r I) {
	return as[0].(I)
}

func g1I(as ...any) (r I) {
	return as[1].(I)
}
func g2I(as ...any) (r I) {
	return as[2].(I)
}
func g3I(as ...any) (r I) {
	return as[3].(I)
}

func g4I(as ...any) (r I) {
	return as[4].(I)
}
func g5I(as ...any) (r I) {
	return as[5].(I)
}

func g0U(as ...any) (r U) {
	return as[0].(U)
}
func g1U(as ...any) (r U) {
	return as[1].(U)
}
func g2U(as ...any) (r U) {
	return as[2].(U)
}
func g3U(as ...any) (r U) {
	return as[3].(U)
}

func g4U(as ...any) (r U) {
	return as[4].(U)
}
func g5U(as ...any) (r U) {
	return as[5].(U)
}

func g0d(as ...any) (r d) {
	return as[0].(d)
}
func g1d(as ...any) (r d) {
	return as[1].(d)
}
func g2d(as ...any) (r d) {
	return as[2].(d)
}
func g3d(as ...any) (r d) {
	return as[3].(d)
}
func g4d(as ...any) (r d) {
	return as[4].(d)
}
func g5d(as ...any) (r d) {
	return as[5].(d)
}

func g0d4(as ...any) (r d4) {
	return as[0].(d4)
}
func g1d4(as ...any) (r d4) {
	return as[1].(d4)
}
func g2d4(as ...any) (r d4) {
	return as[2].(d4)
}
func g3d4(as ...any) (r d4) {
	return as[3].(d4)
}
func g4d4(as ...any) (r d4) {
	return as[4].(d4)
}
func g5d4(as ...any) (r d4) {
	return as[5].(d4)
}

func g0d2(as ...any) (r d2) {
	return as[0].(d2)
}
func g1d2(as ...any) (r d2) {
	return as[1].(d2)
}
func g2d2(as ...any) (r d2) {
	return as[2].(d2)
}
func g3d2(as ...any) (r d2) {
	return as[3].(d2)
}
func g4d2(as ...any) (r d2) {
	return as[4].(d2)
}
func g5d2(as ...any) (r d2) {
	return as[5].(d2)
}

func g0dd(as ...any) (r dd) {
	return as[0].(dd)
}
func g1dd(as ...any) (r dd) {
	return as[1].(dd)
}
func g2dd(as ...any) (r dd) {
	return as[2].(dd)
}
func g3dd(as ...any) (r dd) {
	return as[3].(dd)
}
func g4dd(as ...any) (r dd) {
	return as[4].(dd)
}
func g5dd(as ...any) (r dd) {
	return as[5].(dd)
}

func g0u(as ...any) (r u) {
	return as[0].(u)
}
func g1u(as ...any) (r u) {
	return as[1].(u)
}
func g2u(as ...any) (r u) {
	return as[2].(u)
}
func g3u(as ...any) (r u) {
	return as[3].(u)
}
func g4u(as ...any) (r u) {
	return as[4].(u)
}
func g5u(as ...any) (r u) {
	return as[5].(u)
}

func g0u4(as ...any) (r u4) {
	return as[0].(u4)
}
func g1u4(as ...any) (r u4) {
	return as[1].(u4)
}
func g2u4(as ...any) (r u4) {
	return as[2].(u4)
}
func g3u4(as ...any) (r u4) {
	return as[3].(u4)
}
func g4u4(as ...any) (r u4) {
	return as[4].(u4)
}
func g5u4(as ...any) (r u4) {
	return as[5].(u4)
}

func g0u2(as ...any) (r u2) {
	return as[0].(u2)
}
func g1u2(as ...any) (r u2) {
	return as[1].(u2)
}
func g2u2(as ...any) (r u2) {
	return as[2].(u2)
}
func g3u2(as ...any) (r u2) {
	return as[3].(u2)
}
func g4u2(as ...any) (r u2) {
	return as[4].(u2)
}
func g5u2(as ...any) (r u2) {
	return as[5].(u2)
}

func g0uu(as ...any) (r uu) {
	return as[0].(uu)
}
func g1uu(as ...any) (r uu) {
	return as[1].(uu)
}
func g2uu(as ...any) (r uu) {
	return as[2].(uu)
}
func g3uu(as ...any) (r uu) {
	return as[3].(uu)
}
func g4uu(as ...any) (r uu) {
	return as[4].(uu)
}
func g5uu(as ...any) (r uu) {
	return as[5].(uu)
}

func g0b(as ...any) (r bool) {
	return as[0].(bool)
}
func g1b(as ...any) (r bool) {
	return as[1].(bool)
}
func g2b(as ...any) (r bool) {
	return as[2].(bool)
}
func g3b(as ...any) (r bool) {
	return as[3].(bool)
}

func g4b(as ...any) (r bool) {
	return as[4].(bool)
}
func g5b(as ...any) (r bool) {
	return as[5].(bool)
}

//需要一个有时间,有空间,有关系链接, 食物时间线的一个数据库;

// wmap word map key value;
type word string

func w1clo(ws []word) (r []word) {
	for _, w := range ws {
		r = append(r, w)
	}
	return r
}

// word map;
type wmap[V any] struct {
	Root *btree[*wmitem[V]]
}

type wmitem[V any] struct {
	ek []word
	v  V
	bv bool
	i  *btree[*wmitem[V]] //children
}

func wmitemcmp[V any](a, b *wmitem[V]) int {
	if a.ek[0] < b.ek[0] {
		return -1
	} else if a.ek[0] > b.ek[0] {
		return 1
	} else {
		return 0
	}
}

func newwmap[V any]() *wmap[V] {
	w := &wmap[V]{}
	return w
}

func (w *wmap[V]) put(kb []word, val V) (er error) {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	if w.Root == nil {
		w.Root = &btree[*wmitem[V]]{v: &wmitem[V]{ek: kb, v: val, bv: true, i: nil}}
		return nil
	}
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			cur.put(wmitemcmp, &wmitem[V]{ek: w1clo(ke), v: val, bv: true, i: nil})
			return nil
		} else {
			cur = i
			ke = ke[1:]
		}
	}
	return er
}

func (w *wmap[V]) get(kb []word) (v *btree[*wmitem[V]]) {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			return nil
		} else {
			cur = i
			ke = ke[1:]
		}
	}
	return cur
}

func (w *wmap[V]) del(kb []word) error {
	if len(kb) == 0 {
		return nil
	}
	var cp *btree[*wmitem[V]]
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			return nil
		} else {
			cp = cur
			cur = i
			ke = ke[1:]
		}
	}
	if cp == nil || cur.v.i != nil {
		cur.v.bv = false
		var v V
		cur.v.v = v
		return nil
	} else {
		w.Root = cp.del(wmitemcmp, &wmitem[V]{ek: ke})
		return nil
	}
}

// max match
func (w *wmap[V]) maxma(kb []word) (ma *btree[*wmitem[V]], wrem []word) {
	if len(kb) == 0 {
		return nil, kb
	}
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			return cur, ke
		} else {
			cur = i
			ke = ke[1:]
		}
	}
	return cur, []word{}
}

func (w *wmap[V]) rng(itf func(k []word, v V) bool) int {
	return w.rngc([]word{}, w.Root, itf)
}

// rng  child function;
func (w *wmap[V]) rngc(ws []word, bt *btree[*wmitem[V]], itf func(k []word, v V) bool) int {
	it := bt.newiter(wmitemcmp, nil)
	for it.next() {
		n := len(ws)
		ws = append(ws, it.key().v.ek...)
		if it.key().v.bv {
			itf(ws, it.key().v.v)
		}
		if it.key().v.i != nil {
			rl := w.rngc(ws, it.key().v.i, itf)
			if rl != 0 {
				return rl
			}
		}
		ws = ws[:n]
	}
	return 0
}

// range  beggin from back;
func (w *wmap[V]) rngb(itf func(k []word, v V) bool) int {
	return w.rngbc([]word{}, w.Root, itf)
}

// rngb  child function;
func (w *wmap[V]) rngbc(ws []word, bt *btree[*wmitem[V]], itf func(k []word, v V) bool) int {
	it := bt.newbiter(wmitemcmp, nil)
	for it.next() {
		n := len(ws)
		ws = append(ws, it.key().v.ek...)
		if it.key().v.i != nil {
			rl := w.rngbc(ws, it.key().v.i, itf)
			if rl != 0 {
				return rl
			}
		}
		if it.key().v.bv {
			itf(ws, it.key().v.v)
		}
		ws = ws[:n]
	}
	return 0
}

func (w *wmap[V]) clear() {
	w.Root = nil
}

// type name
func tn(v any) s {
	if v != nil {
		return reflect.TypeOf(v).String()
	} else {
		return "nil"
	}
}

// type string after 1 dot;
func tsa1(v any) s {
	if v != nil {
		str := reflect.TypeOf(v).String()
		p := strings.Index(str, ".")
		if p == -1 {
			return ""
		} else {
			return str[p+1:]
		}
	} else {
		return "nil"
	}
}

// type string after n dot;
func tsa(v any, n int) s {
	if v != nil {
		str := reflect.TypeOf(v).String()
		tys := strings.Split(str, ".")
		if n < len(tys) {
			return sjoin(tys[n:], ".")
		} else {
			return ""
		}
	} else {
		return "nil"
	}
}

// value type string no first
func tps(v any) s {
	if v != nil {
		tstr := reflect.TypeOf(v).String()
		p := strings.Index(tstr, ".")
		if p == -1 {
			return tstr
		} else {
			return tstr[p+1:]
		}
	} else {
		return "nil"
	}
}

// type print
func tp(v any) {
	if v != nil {
		dpr("type", reflect.TypeOf(v).String())
	} else {
		dpr("type nil")
	}
}

// type print error
func tpe(v any) {
	if v != nil {
		dpr("error type", reflect.TypeOf(v).String())
	} else {
		dpr("error type nil")
	}
}

// app funcs
// app dir
func apdi() string {
	appdir, _ := filepath.Abs(filepath.Dir(os.Args[0]))
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

// compare any
func acmp(a, b any) int {
	var s1, s2 s
	switch v := a.(type) {
	case s:
		s1 = v
	case z:
		s1 = s(v)
	case bool:
		s1 = Bas(v)
	case int8:
		s1 = dds(v)
	case int16:
		s1 = d2s(v)
	case int32:
		s1 = d4s(v)
	case int64:
		s1 = ds(v)
	case int:
		s1 = Is(v)
	case uint8:
		s1 = uus(v)
	case uint16:
		s1 = u2s(v)
	case uint32:
		s1 = u4s(v)
	case uint64:
		s1 = us(v)
	case uint:
		s1 = Us(v)
	case []string:
		s1 = sjoin(v, "\n")
	case []z:
		s1 = s(bytes.Join(v, z("\n")))
	default:
		E("type error", tn(a), a)
	}

	switch v := b.(type) {
	case s:
		s2 = v
	case z:
		s2 = s(v)
	case bool:
		s2 = Bas(v)
	case int8:
		s2 = dds(v)
	case int16:
		s2 = d2s(v)
	case int32:
		s2 = d4s(v)
	case int64:
		s2 = ds(v)
	case int:
		s2 = Is(v)
	case uint8:
		s2 = uus(v)
	case uint16:
		s2 = u2s(v)
	case uint32:
		s2 = u4s(v)
	case uint64:
		s2 = us(v)
	case uint:
		s2 = Us(v)
	case []string:
		s2 = sjoin(v, "\n")
	case []z:
		s2 = s(bytes.Join(v, z("\n")))
	default:
		E("type error", tn(a), a)
	}
	return strings.Compare(s1, s2)
}

func sleep(ns int64) {
	time.Sleep(time.Duration(ns))
}

// parenthesis
func paren(v s) s {
	if v != "" {
		return "(" + v + ")"
	} else {
		return ""
	}
}

// brack
func brack(v s) s {
	if v != "" {
		return "[" + v + "]"
	} else {
		return ""
	}
}

// brace
func brace(v s) s {
	if v != "" {
		return "{" + v + "}"
	} else {
		return ""
	}
}

type CodeChar = byte

// suport go code;
func code2lines(src []CodeChar) (ls [][]byte, er error) {
	p := 0
	pp := 0
	mustlfend := isSemicolonHeadSentence(src, p)
	for p < len(src) {
		var er error
		switch src[p] {
		case '(':
			p += 1
			p, er = zuntil(src, p, ")")
		case '[':
			p += 1
			p, er = zuntil(src, p, "]")
		case '{':
			p += 1
			p, er = zuntil(src, p, "}")
		case '\'':
			p += 1
			p, er = zuntil(src, p, "'")
		case '"':
			p += 1
			p, er = zuntil(src, p, "\"")
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			p += 1
			switch src[p] {
			case 'x':
				p += 3
			case 'u':
				p += 9
			case 't':
				p += 1
			case 'r':
				p += 1
			case 'n':
				p += 1
			case '\'':
				p += 1
			case '"':
				p += 1
			case '\\':
				p += 1
			case 'd': //regex \d
				p += 1
			case 's': //regex \s
				p += 1
			case 'p': //regex \p{HAN} \p{PUNCT}
				p += 1
			default:
				return nil, errors.New("unescape error at:" + Is(p))
			}
		case '\r', '\n':
			ls = append(ls, src[pp:p])
			for src[p] == '\r' || src[p] == '\n' || src[p] == ' ' || src[p] == '\t' {
				p += 1
			}
			mustlfend = isSemicolonHeadSentence(src, p)
			pp = p
		case ';':
			if mustlfend == false {
				ls = append(ls, src[pp:p])
				p += 1
				mustlfend = isSemicolonHeadSentence(src, p)
				pp = p
			} else {
				p += 1
			}
		default:
			p += 1
		}
		if er != nil {
			return nil, er
		}
	}
	if pp < len(src) {
		ls = append(ls, src[pp:])
	}
	return
}

func codeTrimSpace(code []CodeChar) (co []CodeChar) {
	var p int
	for p < len(code) {
		if code[p] == ' ' || code[p] == '\t' || code[p] == '\r' || code[p] == '\n' {
			p += 1
		} else {
			break
		}
	}
	var p1 = len(code) - 1
	for p1 >= 0 {
		if code[p1] == ' ' || code[p1] == '\t' || code[p1] == '\r' || code[p1] == '\n' {
			p1 -= 1
		} else {
			break
		}
	}
	return code[p : p1+1]
}

func isSemicolonHeadSentence(src []CodeChar, p int) (b bool) {
	i := bytes.IndexAny(src[p:], " \t\r\n")
	if i != -1 {
		v := s(src[p : p+i])
		switch v {
		case "if", "for":
			return true
		}
	}
	return false
}

// 直到找到字符串才结束;返回位置包含接受字符串长度;
func zuntil(src []CodeChar, p int, et string) (np int, err error) {
	np = p
	for np < len(src) {
		switch src[np] {
		case '(':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = zuntil(src, np, ")")
			}
		case '[':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = zuntil(src, np, "]")
			}
		case '{':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = zuntil(src, np, "}")
			}
		case ')':
			if et == ")" {
				return np + 1, nil
			} else {
				np += 1
			}
		case ']':
			if et == "]" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '}':
			if et == "}" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '\'':
			if et == "'" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "\"") {
				np, err = zuntil(src, np, "'")
			}
		case '"':
			if et == "\"" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "'") {
				np, err = zuntil(src, np, "\"")
			}
		case '`':
			if et == "`" {
				return np + 1, nil
			}
			np += 1
			if !(et == "\"" || et == "'") {
				np, err = zuntil(src, np, "`")
			}
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			np += 1
			if et == "\"" {
				switch src[np] {
				case 'x':
					np += 3
				case 'u':
					np += 9
				case 'h':
					np += 3
				case 't':
					np += 1
				case 'r':
					np += 1
				case 'n':
					np += 1
				case '\'':
					np += 1
				case '"':
					np += 1
				case '\\':
					np += 1
				case 'd': //regex \d
					np += 1
				case 's': //regex \s
					np += 1
				case 'p': //regex \p{HAN} \p{PUNCT}
					np += 1
				default:
					return np, errors.New("error at:" + Is(np) + " unknow to escape char:" + s([]byte{src[np]}))
				}
			}
		case '/':
			if np+1 < len(src) && src[np+1] == '/' {
				for np < len(src) && src[np] != '\n' {
					np += 1
				}
			} else if np+1 < len(src) && src[np+1] == '*' {
				np += 2
				for np+1 < len(src) && !(src[np] == '*' && src[np+1] == '/') {
					np += 1
				}
			}
		default:
			np += 1
		}
		if err != nil {
			return np, err
		}
		if bytes.HasPrefix(src[np:], z(et)) {
			return np + len(et), nil
		}
	}
	return np, err
}

// 直到找到多个字符串中的一个才结束;返回位置不包含结束字符串长度;
func zuntils(src []CodeChar, p int, et []string) (np int, etma string, err error) {
	np = p
	for np < len(src) {
		switch src[np] {
		case '(':
			np += 1
			if ssi(et, "\"") == -1 && ssi(et, "`") == -1 && ssi(et, "'") == -1 {
				np, err = zuntil(src, np, ")")
			}
		case '[':
			np += 1
			if ssi(et, "\"") == -1 && ssi(et, "`") == -1 && ssi(et, "'") == -1 {
				np, err = zuntil(src, np, "]")
			}
		case '{':
			np += 1
			if ssi(et, "\"") == -1 && ssi(et, "`") == -1 && ssi(et, "'") == -1 {
				np, err = zuntil(src, np, "}")
			}
		case ')':
			if ins(")", et...) {
				return np, ")", nil
			} else {
				np += 1
			}
		case ']':
			if ins("]", et...) {
				return np, "]", nil
			} else {
				np += 1
			}
		case '}':
			if ins("}", et...) {
				return np, "}", nil
			} else {
				np += 1
			}
		case '\'':
			if ssi(et, "'") != -1 {
				return np + 1, "'", nil
			}
			np += 1
			if ssi(et, "`") == -1 && ssi(et, "\"") == -1 {
				np, _, err = zuntils(src, np, []string{"'"})
			}
		case '"':
			if ssi(et, "\"") != -1 {
				return np + 1, "\"", nil
			}
			np += 1
			if ssi(et, "`") == -1 && ssi(et, "'") == -1 {
				np, _, err = zuntils(src, np, []string{"\""})
			}
		case '`':
			if ssi(et, "`") != -1 {
				return np + 1, "`", nil
			}
			np += 1
			if ssi(et, "\"") == -1 && ssi(et, "'") == -1 {
				np, _, err = zuntils(src, np, []string{"`"})
			}
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			np += 1
			if ins("\"", et...) {
				switch src[np] {
				case 'x':
					np += 3
				case 'u':
					np += 9
				case 'h':
					np += 3
				case 't':
					np += 1
				case 'r':
					np += 1
				case 'n':
					np += 1
				case '\'':
					np += 1
				case '"':
					np += 1
				case '\\':
					np += 1
				case 'd': //regex \d
					np += 1
				case 's': //regex \s
					np += 1
				case 'p': //regex \p{HAN} \p{PUNCT}
					np += 1
				default:
					return np, etma, errors.New("error at:" + Is(np) + " unknow to escape char:" + s([]byte{src[np]}))
				}
			}
		case '/':
			if np+1 < len(src) && src[np+1] == '/' {
				for np < len(src) && src[np] != '\n' {
					np += 1
				}
			} else if np+1 < len(src) && src[np+1] == '*' {
				np += 2
				for np+1 < len(src) && !(src[np] == '*' && src[np+1] == '/') {
					np += 1
				}
			}
		default:
			np += 1
		}
		if err != nil {
			return np, etma, err
		}
		if etma = zpress(src[np:], et); len(etma) > 0 {
			return np, etma, nil
		}
	}
	return np, etma, err
}

func psz2(a []z) {
	for _, v := range a {
		dpr(s(v))
	}
}

func codeFirstWord(src []CodeChar, p int) string {
	i := bytes.IndexAny(src[p:], " \t\r\n+-*/({[!@#$%^&*<>,./?:;'\"|\\`~")
	if i != -1 {
		return s(src[p : p+i])
	}
	return ""
}

func codeLineSplit(li []CodeChar) (phs [][]CodeChar) {
	re := regexp.MustCompile("([ \t]+|[a-z" + cnchars + "_][a-z0-9" + cnchars + "_]+|[\r\n]+|[0-9]+([.][0-9]+)?([e][0-9]+)?|[`][^`]*[`]|{|}|[\\[]|[\\]]|[(]|[)]|[\\+]|[-]|[*]|[/]|[%]|&|[|]|~|^|<<|>>|&~|[+]=|-=||[*]=|/=|%=|&=|[|]=|~=|<<=|>>=|&~=|&&|[|][|]|[+][+]|[-][-]|==|<|>|=|!||!=|<=|>=|:=|...|,|.|;|:|[?]|#)")
	ms := re.FindAllSubmatchIndex(li, -1)
	pr := 0
	for i := 0; i < len(ms); i += 1 {
		if pr != ms[i][0] {
			phs = append(phs, li[pr:ms[i][0]])
		}
		phs = append(phs, li[ms[i][0]:ms[i][1]])
		pr = ms[i][1]
	}
	if pr != len(li) {
		phs = append(phs, li[pr:])
	}
	return phs
}

func ruenq(v rune) string {
	return quoteChar(v)
}

func rudeq(v string) rune {
	return unquoteChar(v)
}

func quoteChar(v rune) string {
	if cncharsm[v] {
		return "'" + string([]rune{v}) + "'"
	} else {
		switch v {
		case 0:
			return "'\\x00'"
		case '\\':
			return "'\\\\'"
		case '\r':
			return "'\\r'"
		case '\n':
			return "'\\n'"
		case '\t':
			return "'\\t'"
		case '\'':
			return "'\\''"
		default:
			if v < 32 {
				return "'\\" + fmt.Sprintf("%02x", v) + "'"
			} else if v == 127 {
				return "'\\" + fmt.Sprintf("%02x", 127) + "'"
			} else {
				return "'" + string([]rune{v}) + "'"
			}
		}
	}
}

func unquoteChar(v string) (r rune) {
	if len(v) > 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		v0 := v[1 : len(v)-1]
		if v0[0] == '\\' {
			switch v0[1:] {
			case "\\":
				return '\\'
			case "r":
				return '\r'
			case "n":
				return '\n'
			case "t":
				return '\t'
			case "'":
				return '\''
			default:
				if v0[1] == 'x' {
					return rune(hI(v0[1:]))
				} else if v0[1] == 'u' {
					return rune(hI(v0[1:]))
				}
				E("unknow enescape sequence", v)
			}
		} else {
			return []rune(v0)[0]
		}
	}
	return 0
}

// bool return string;
func Brs(b bool, v string) string {
	if b {
		return v
	}
	return ""
}

func BufWriteln(bf *bytes.Buffer, bs z) (wn int, er error) {
	n, _ := bf.Write(bs)
	n1, er1 := bf.Write(z{'\n'})
	return n + n1, er1
}

// convert any string to regex string;
func RegexStr(a string) (o string) {
	obs := z{}
	for _, b := range z(a) {
		switch b {
		case '*':
			obs = append(obs, z("[*]")...)
		case '?':
			obs = append(obs, z("[?]")...)
		case '.':
			obs = append(obs, z("[.]")...)
		case '+':
			obs = append(obs, z("[+]")...)
		case '(':
			obs = append(obs, z("[(]")...)
		case ')':
			obs = append(obs, z("[)]")...)
		case '[':
			obs = append(obs, z("[\\[]")...)
		case ']':
			obs = append(obs, z("[\\]]")...)
		case '{':
			obs = append(obs, z("[{]")...)
		case '}':
			obs = append(obs, z("[}]")...)
		default:
			obs = append(obs, b)
		}
	}
	return string(obs)
}

func WordChainQuestionMatch(wc, queswc []string) bool {
	wcs := ""
	for i := 0; i < len(wc); i += 1 {
		if i == 0 {
			wcs += wc[i]
		} else {
			wcs += " " + wc[i]
		}
	}
	queswcres := ""
	for i := 0; i < len(queswc); i += 1 {
		if queswc[i] == "?" {
			queswcres += ".*?"
		} else {
			if i == 0 {
				queswcres += RegexStr(queswc[i])
			} else {
				queswcres += " " + RegexStr(queswc[i])
			}
		}
	}
	re, bre := regexp.Compile(queswcres)
	if bre == nil {
		return re.MatchString(wcs)
	}
	return false
}

func Imod(v1, v2 I) I {
	return v1 % v2
}

func Umod(v1, v2 U) U {
	return v1 % v2
}

func dmod(v1, v2 d) d {
	return v1 % v2
}

func umod(v1, v2 u) u {
	return v1 % v2
}

func fmod(v1, v2 f) f {
	return (f(v1/v2) - f(d(v1/v2))) * v2
}

func f4mod(v1, v2 f4) f4 {
	return (f4(v1/v2) - f4(d(v1/v2))) * v2
}

func date2days(year, mon, day d) d {
	monday := d0
	for moni := d1; moni <= mon; moni += 1 {
		switch moni {
		case 1, 3, 5, 7, 8, 10, 12:
			monday += 31
			if moni == mon && !(day >= 1 && day <= 31) {
				ppr("月份日期错误")
			}
		case 2:
			if year%4 == 0 && year%100 != 0 || year%400 == 0 {
				monday += 29
				if moni == mon && !(day >= 1 && day <= 29) {
					ppr("月份日期错误")
				}
			} else {
				monday += 28
				if moni == mon && !(day >= 1 && day <= 28) {
					ppr("月份日期错误")
				}
			}
		case 4, 6, 9, 11:
			monday += 30
			if moni == mon && !(day >= 1 && day <= 30) {
				ppr("月份日期错误")
			}
		default:
			ppr("月份值错误")
		}
	}
	return 365*year + (year/4 - (year / 100) + (year / 400)) + monday + day
}

func fm(fs s, v any) string {
	return fmt.Sprintf(fs, v)
}

func nt2wtz(na d) z {
	return z(nt2wt(na))
}

// nano time to wlbai time format:D20251104T160418.193878024
func nt2wt(na d) string {
	na = dabs(na)
	t1 := time.Unix(na/1000000000, na%1000000000) //会自动本地时区
	formatstr := t1.Format("D20060102T150405.999999999")
	return formatstr
	nasec := na % 1000000000
	na /= 1000000000
	sec := na % 60
	na -= sec
	min := (na % 3600) / 60
	na -= min * 60
	hour := (na % (24 * 3600)) / 3600
	na -= hour * 3600
	if na == 0 {
		if nasec > 0 {
			return "T" + fm("%02d", hour) + fm("%02d", min) + fm("%02d", sec) + "." + fm("%09d", nasec)
		} else {
			return "T" + fm("%02d", hour) + fm("%02d", min) + fm("%02d", sec)
		}
	} else {
		days := na / (24 * 3600)
		year, mon, day := days2date(days)
		if nasec > 0 {
			return "D" + fm("%04d", year) + fm("%02d", mon) + fm("%02d", day) + "T" + fm("%02d", hour) + fm("%02d", min) + fm("%02d", sec) + "." + fm("%09d", nasec)
		} else {
			return "D" + fm("%04d", year) + fm("%02d", mon) + fm("%02d", day) + "T" + fm("%02d", hour) + fm("%02d", min) + fm("%02d", sec)
		}
	}
}

// time.Time to wlbai time format;
func tmwt(t time.Time) string {
	return t.Format("D20060102T150405.999999999")
}

// wlbai time format to time.Time
func wttm(wt string) (t time.Time, er error) {
	var tie error
	switch len(wt) {
	case 31:
		t, tie = time.Parse("D20060102T150405.999999999Z0700", s(wt))
	case 28:
		t, tie = time.Parse("D20060102T150405.999999Z0700", s(wt))
	case 25:
		t, tie = time.Parse("D20060102T150405.999Z0700", s(wt))
	case 21:
		t, tie = time.Parse("D20060102T150405Z0700", s(wt))
	case 19:
		t, tie = time.Parse("D20060102T1504Z0700", s(wt))
	case 14:
		if wt[9] == 'Z' {
			t, tie = time.Parse("D20060102Z0700", s(wt))
		} else {
			t, tie = time.ParseInLocation("D20060102T1504", s(wt), time.Local)
		}
	case 26:
		t, tie = time.ParseInLocation("D20060102T150405.999999999", s(wt), time.Local)
	case 23:
		t, tie = time.ParseInLocation("D20060102T150405.999999", s(wt), time.Local)
	case 20:
		t, tie = time.ParseInLocation("D20060102T150405.999", s(wt), time.Local)
	case 16:
		t, tie = time.ParseInLocation("D20060102T150405", s(wt), time.Local)
	case 9:
		t, tie = time.ParseInLocation("D20060102", s(wt), time.Local)
	default:
		tie = errors.New("未知字符串时间表达式:" + wt)
	}
	return t, tie
}

func days2date(days d) (year, mon, day d) {
	basetime := time.Date(0, 0, 0, 0, 0, 0, 0, time.UTC)
	targettime := basetime.Add(time.Duration(days) * 24 * time.Hour)
	return d(targettime.Year()), d(targettime.Month()), d(targettime.Day())
}

// 获取年对应月的天数;
func YearMonthDay(year, month int) int {
	monthdaymax := 31
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		monthdaymax = 31
	case 4, 6, 9, 11:
		monthdaymax = 30
	case 2:
		if year > 0 {
			if year%4 == 0 && year%100 != 0 {
				monthdaymax = 29
			} else if year%400 == 0 {
				monthdaymax = 29
			} else {
				monthdaymax = 28
			}
		}
	}
	return monthdaymax
}

func z16(v z) z {
	if len(v) > 16 {
		return v[:16]
	}
	return v
}

func z32(v z) z {
	if len(v) > 32 {
		return v[:32]
	}
	return v
}

func z64(v z) z {
	if len(v) > 64 {
		return v[:64]
	}
	return v
}

func z128(v z) z {
	if len(v) > 128 {
		return v[:128]
	}
	return v
}

func z256(v z) z {
	if len(v) > 256 {
		return v[:256]
	}
	return v
}

func z512(v z) z {
	if len(v) > 512 {
		return v[:512]
	}
	return v
}

func s16(v s) s {
	if len(v) > 16 {
		return v[:16]
	}
	return v
}

func s32(v s) s {
	if len(v) > 32 {
		return v[:32]
	}
	return v
}

func s64(v s) s {
	if len(v) > 64 {
		return v[:64]
	}
	return v
}

func s128(v s) s {
	if len(v) > 128 {
		return v[:128]
	}
	return v
}

func s256(v s) s {
	if len(v) > 256 {
		return v[:256]
	}
	return v
}

func s512(v s) s {
	if len(v) > 512 {
		return v[:512]
	}
	return v
}

func zs16(v any) s {
	switch n := v.(type) {
	case z:
		return s(z16(n))
	case s:
		return s16(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs32(v any) s {
	switch n := v.(type) {
	case z:
		return s(z32(n))
	case s:
		return s32(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs64(v any) s {
	switch n := v.(type) {
	case z:
		return s(z64(n))
	case s:
		return s64(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs128(v any) s {
	switch n := v.(type) {
	case z:
		return s(z128(n))
	case s:
		return s128(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs256(v any) s {
	switch n := v.(type) {
	case z:
		return s(z256(n))
	case s:
		return s256(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs512(v any) s {
	switch n := v.(type) {
	case z:
		return s(z512(n))
	case s:
		return s512(n)
	default:
		return fm("%v", v)
	}
	return ""
}

// string cn char width length;
func scl(v s) int {
	vu := []rune(v)
	var encnt, cncnt int
	for _, c := range vu {
		if c >= 1 && c < 128 {
			encnt += 1
		} else {
			cncnt += 1
		}
	}
	return cncnt + encnt/2
}

func parseNum(li z, p int) (num float64, pn int, b bool) {
	//解析og2数值;
	if len(li) == 0 {
		return 0, 0, false
	}
	np := p
	if li[np] == '-' && isd(li[np+1]) {
		np += 1
	}
	var n1e, n2b, n2e, n3b int
	if isd(li[np+1]) {
		np += 1
		for ; np < len(li); np += 1 {
			if isd(li[np]) {
				continue
			} else if li[np] == '.' && isd(li[np+1]) {
				np += 2
				for ; np < len(li); np += 1 {
					if isd(li[np]) {
						continue
					} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
						n1e = np
						n3b = np + 2
						np += 3
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							} else if li[np] == '.' && isd(li[np+1]) {
								np += 2
								for ; np < len(li); np += 1 {
									if isd(li[np]) {
										continue
									}
								}
								return math.Pow(szf(li[p:n1e]), szf(li[n3b:np])), np, true
							}
						}
						return math.Pow(szf(li[p:n1e]), szf(li[n3b:np])), np, true
					} else if li[np] == '*' && isd(li[np+1]) {
						n1e = np
						n2b = np + 1
						np += 2
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							} else if li[np] == '.' && isd(li[np+1]) {
								np += 2
								for ; np < len(li); np += 1 {
									if isd(li[np]) {
										continue
									} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
										n2e = np
										n3b = np + 2
										np += 3
										for ; np < len(li); np += 1 {
											if isd(li[np]) {
												continue
											} else if li[np] == '.' && isd(li[np+1]) {
												np += 2
												for ; np < len(li); np += 1 {
													if isd(li[np]) {
														continue
													}
												}
												return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
											} else {
												break
											}
										}
										return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
									} else {
										break
									}
								}
								return math.Pow(szf(li[p:n1e]), szf(li[n2b:np])), np, true
							} else {
								break
							}
						}
						return szf(li[p:n1e]) * szf(li[n2b:np]), np, true
					} else {
						break
					}
				}
				return szf(li[p:np]), np, true
			} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
				n1e = np
				n3b = np + 2
				np += 3
				for ; np < len(li); np += 1 {
					if isd(li[np]) {
						continue
					} else if li[np] == '.' && isd(li[np+1]) {
						np += 2
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							}
						}
						return math.Pow(szf(li[p:n1e]), szf(li[n3b:np])), np, true
					} else {
						break
					}
				}
				return math.Pow(szf(li[p:n1e]), szf(li[n3b:np])), np, true
			} else if li[np] == '*' && isd(li[np+1]) {
				n1e = np
				n2b = np + 1
				np += 2
				for ; np < len(li); np += 1 {
					if isd(li[np]) {
						continue
					} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
						n2e = np
						n3b = np + 2
						np += 3
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							} else if li[np] == '.' && isd(li[np+1]) {
								np += 2
								for ; np < len(li); np += 1 {
									if isd(li[np]) {
										continue
									}
								}
								return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
							} else {
								break
							}
						}
						return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
					} else if li[np] == '.' && isd(li[np+1]) {
						np += 2
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
								n2e = np
								n3b = np + 2
								np += 3
								for ; np < len(li); np += 1 {
									if isd(li[np]) {
										continue
									} else if li[np] == '.' && isd(li[np+1]) {
										np += 2
										for ; np < len(li); np += 1 {
											if isd(li[np]) {
												continue
											}
										}
										return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
									} else {
										break
									}
								}
								return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
							} else {
								break
							}
						}
						return szf(li[p:n1e]) * szf(li[n2b:np]), np, true
					} else {
						break
					}
				}
				return szf(li[p:n1e]) * szf(li[n2b:np]), np, true
			} else {
				break
			}
		}
		return szf(li[p:np]), np, true
	}
	return 0, 0, false
}

// dir compare with file size and time;
func dicmp(dir1, dir2 s) (di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq []string) {
	dir1 = distd(dir1)
	dir2 = distd(dir2)
	dicmpi(dir1, dir2, dir1, true, 0, &di1dinotin2, &di1finotin2, &sizemodnoteq, &hashnoteq)
	dicmpi(dir2, dir1, dir2, false, 0, &di2dinotin1, &di2finotin1, nil, nil)
	return di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq
}

// dir compare inner;hashcomparetype 0 no hash compare, 1 after size and time compare, 2 always compare with hash first;
func dicmpi(dir1rt, dir2rt, dir1 s, bchecksizemodtime bool, hashcomparetype int, di1dinotin2, di1finotin2, sizemodnoteq, hashnoteq *[]string) {
	dies, _ := os.ReadDir(dir1)
	if len(dies) > 0 {
		for _, di := range dies {
			dif, dife := di.Info()
			if dife != nil {
				dpr(dife)
				continue
			}
			if di.IsDir() {
				dipa := distd(dir1 + "/" + di.Name())
				if !die(dir2rt + "/" + dipa[len(dir1rt):]) {
					*di1dinotin2 = append(*di1dinotin2, dipa+"\t"+ds(dif.Size())+"\t"+tfntsec(dif.ModTime()))
				}
				dicmpi(dir1rt, dir2rt, dir1+"/"+di.Name(), bchecksizemodtime, hashcomparetype, di1dinotin2, di1finotin2, sizemodnoteq, hashnoteq)
			} else {
				fipa := fistd(dir1 + "/" + di.Name())
				if !fie(dir2rt + "/" + fipa[len(dir1rt):]) {
					*di1finotin2 = append(*di1finotin2, fipa+"\t"+ds(dif.Size())+"\t"+tfntsec(dif.ModTime()))
				} else if bchecksizemodtime {
					st1, _ := os.Stat(fipa)
					st2, _ := os.Stat(dir2rt + "/" + fipa[len(dir1rt):])
					if hashcomparetype == 2 {
						f1sha256 := fisha1(fipa)
						f2sha256 := fisha1(dir2rt + "/" + fipa[len(dir1rt):])
						if f1sha256 != f2sha256 {
							*hashnoteq = append(*hashnoteq, fipa+"\t"+ds(st1.Size())+"\t"+tfntsec(st1.ModTime())+"\t"+f1sha256+"\t"+fistd(dir2rt+"/"+fipa[len(dir1rt):])+"\t"+ds(st2.Size())+"\t"+tfntsec(st2.ModTime())+"\t"+f2sha256)
						}
					} else {
						if st1.Size() != st2.Size() || st1.ModTime() != st2.ModTime() {
							*sizemodnoteq = append(*sizemodnoteq, fipa+"\t"+ds(st1.Size())+"\t"+tfntsec(st1.ModTime())+"\t"+fistd(dir2rt+"/"+fipa[len(dir1rt):])+"\t"+ds(st2.Size())+"\t"+tfntsec(st2.ModTime()))
						} else if hashcomparetype == 1 {
							f1sha256 := fisha1(fipa)
							f2sha256 := fisha1(dir2rt + "/" + fipa[len(dir1rt):])
							if f1sha256 != f2sha256 {
								*hashnoteq = append(*hashnoteq, fipa+"\t"+ds(st1.Size())+"\t"+tfntsec(st1.ModTime())+"\t"+f1sha256+"\t"+fistd(dir2rt+"/"+fipa[len(dir1rt):])+"\t"+ds(st2.Size())+"\t"+tfntsec(st2.ModTime())+"\t"+f2sha256)
							}
						}
					}
				}
			}
		}
	}
}

// dir compare report;
func dicmpr(dir1, dir2 s) (report []byte) {
	return dicmphar(dir1, dir2, 0)
}

// dir compare report;
func dicmphaonlyr(dir1, dir2 s) (report []byte) {
	return dicmphar(dir1, dir2, 2)
}

func maxd(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func mind(a, b int64) int64 {
	if a > b {
		return b
	}
	return a
}

// dir compare report with hash compare;hashcomparetype 0 no hash compare, 1 after size and time compare, 2 always compare with hash first;
func dicmphar(dir1, dir2 s, hashcomparetype int) (report []byte) {
	di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq := dicmha(dir1, dir2, hashcomparetype)
	if len(sizemodnoteq) > 0 {
		report = append(report, z("dircmp 文件大小修改时间不同:\n")...)
		fiinds := []int{}
		modtims := []int64{}
		for i, fi := range sizemodnoteq {
			st, ste := os.Stat(stf(fi, "\t"))
			if ste == nil {
				fiinds = append(fiinds, i)
				modtims = append(modtims, maxd(st.ModTime().UnixMilli(), fntsec(stb(fi, "\t")).UnixMilli()))
			}
		}
		var itmp int
		var mtmp int64
		qsm[int64](
			dcmp,
			func(i int) {
				itmp = fiinds[i]
				mtmp = modtims[i]
			},
			func(i, j int) {
				fiinds[j], fiinds[i] = fiinds[i], fiinds[j]
				modtims[j], modtims[i] = modtims[i], modtims[j]
			},
			func(i int) {
				fiinds[i] = itmp
				modtims[i] = mtmp
			}, modtims, 0, len(modtims)-1)
		for in := len(fiinds) - 1; in >= 0; in -= 1 {
			ind := fiinds[in]
			fi := sizemodnoteq[ind]
			report = append(report, z(fi)...)
			report = append(report, '\n')
		}
	}
	if len(hashnoteq) > 0 {
		report = append(report, z("dircmp 哈希值不同:\n")...)
		for _, fi := range hashnoteq {
			report = append(report, z(fi)...)
			report = append(report, '\n')
		}
	}
	if len(di1dinotin2) > 0 {
		report = append(report, z("dircmp 目录 "+dir1+" 有 "+dir2+" 没:\n")...)
		for _, di := range di1dinotin2 {
			report = append(report, z(di)...)
			report = append(report, '\n')
		}
	}
	if len(di1finotin2) > 0 {
		report = append(report, z("dircmp 文件 "+dir1+" 有 "+dir2+" 没:\n")...)
		for _, fi := range di1finotin2 {
			report = append(report, z(fi)...)
			report = append(report, '\n')
		}
	}
	if len(di2dinotin1) > 0 {
		report = append(report, z("dircmp 目录"+dir1+" 没 "+dir2+" 有:\n")...)
		for _, di := range di2dinotin1 {
			report = append(report, z(di)...)
			report = append(report, '\n')
		}
	}
	if len(di2finotin1) > 0 {
		report = append(report, z("dircmp 文件"+dir1+" 没 "+dir2+" 有:\n")...)
		for _, fi := range di2finotin1 {
			report = append(report, z(fi)...)
			report = append(report, '\n')
		}
	}
	if len(report) == 0 {
		report = append(report, z("相同")...)
	}
	return report
}

// dir compare with hash compare;
func dicmha(dir1, dir2 s, hashcomparetype int) (di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq []string) {
	dir1 = distd(dir1)
	dir2 = distd(dir2)
	dicmpi(dir1, dir2, dir1, true, hashcomparetype, &di1dinotin2, &di1finotin2, &sizemodnoteq, &hashnoteq)
	dicmpi(dir2, dir1, dir2, false, hashcomparetype, &di2dinotin1, &di2finotin1, nil, nil)
	return di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq
}

// map[string]bool join keys
func msbjk(m map[s]bool) string {
	bs := z{}
	for k, _ := range m {
		if len(bs) > 0 {
			bs = append(bs, ',')
		}
		bs = append(bs, z(k)...)
	}
	return s(bs)
}

// map[string]bool join sort keys
func msbjsk(m map[s]bool) string {
	bs := z{}
	keys := []s{}
	for k, _ := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if len(bs) > 0 {
			bs = append(bs, ',')
		}
		bs = append(bs, z(k)...)
	}
	return s(bs)
}

func in(a any, aa ...any) bool {
	for _, v := range aa {
		if as(a) == as(v) {
			return true
		}
	}
	return false
}

func ins(a any, aa ...string) bool {
	for _, v := range aa {
		if as(a) == as(v) {
			return true
		}
	}
	return false
}

func notin(a any, aa ...any) bool {
	for _, v := range aa {
		if as(a) == as(v) {
			return false
		}
	}
	return true
}

// mod 差多少
func modmiss[T Integer](size, blocksize T) T {
	if size%blocksize == 0 {
		return 0
	} else {
		return blocksize - size%blocksize
	}
}

func workdir() string {
	wordir, _ := os.Getwd()
	return wordir
}

// find sub path
func fdsubpa(subpath string) string {
	if fie(subpath) {
		return subpath
	}
	apdi := appdir()
	if fie(apdi + subpath) {
		return apdi + subpath
	}
	wdir := workdir()
	if fie(wdir + "/" + subpath) {
		return wdir + "/" + subpath
	}
	seinds := psr.FindAllStringSubmatchIndex(apdi, -1)
	for _, ind := range seinds {
		if fie(apdi[:ind[1]] + subpath) {
			return apdi[:ind[1]] + subpath
		}
	}
	rightfilepath := ""
	dialldi(apdi, func(path string, islink bool, de fs.DirEntry) error {
		if fie(path + subpath) {
			rightfilepath = path + subpath
			return e("found")
		}
		return nil
	})
	dialldi(wdir, func(path string, islink bool, de fs.DirEntry) error {
		if fie(path + subpath) {
			rightfilepath = path + subpath
			return e("found")
		}
		return nil
	})
	if len(rightfilepath) > 0 {
		return rightfilepath
	}
	path := os.Getenv("Path")
	var pathls []string
	if runtime.GOOS == "Windows" {
		pathls = strings.Split(path, ";")
	} else {
		pathls = strings.Split(path, ":")
	}
	for _, pa := range pathls {
		if fie(strs(pa) + "/" + subpath) {
			return strs(pa) + "/" + subpath
		}
	}
	wpr("not exist:", subpath)
	return subpath
}

// Point 定义二维坐标点
type Point struct {
	X, Y float64
}

// **degree（阶数）**：推荐使用 **3阶**（三次B样条），曲线光滑度最佳；2阶为二次B样条，光滑度稍弱但计算更快。
// **num（生成点数量）**：数值越大，曲线越细腻，一般取 50~200 即可满足可视化需求。
// - 原始点集数量需 **≥ 阶数 + 1**（如3阶B样条至少需要4个原始点）。
// BSplineFit 生成B样条曲线
// points: 输入的原始坐标点
// degree: 样条曲线阶数（2阶-二次，3阶-三次，推荐3阶更光滑）
// num: 生成的光滑曲线上的点数量
func BSplineFitP(points []Point, degree, num int) ([]Point, error) {
	n := len(points)
	if n < degree+1 {
		return nil, fmt.Errorf("控制点数量需≥阶数+1, 当前n=%d, degree=%d", n, degree)
	}
	if num < 2 {
		return nil, fmt.Errorf("生成点数量需≥2")
	}

	// 1. 构造节点向量（均匀B样条）
	m := n + degree + 1
	knots := make([]float64, m)
	for i := 0; i < m; i++ {
		if i <= degree {
			knots[i] = 0
		} else if i > degree && i < n {
			knots[i] = float64(i-degree) / float64(n-degree)
		} else {
			knots[i] = 1
		}
	}

	// 2. 计算基函数值（德布尔-考克斯算法）
	var basis func(i, k int, t float64) float64
	basis = func(i, k int, t float64) float64 {
		if k == 0 {
			if knots[i] <= t && t < knots[i+1] {
				return 1.0
			}
			return 0.0
		}
		den1 := knots[i+k] - knots[i]
		term1 := 0.0
		if den1 != 0 {
			term1 = (t - knots[i]) / den1 * basis(i, k-1, t)
		}

		den2 := knots[i+k+1] - knots[i+1]
		term2 := 0.0
		if den2 != 0 {
			term2 = (knots[i+k+1] - t) / den2 * basis(i+1, k-1, t)
		}
		return term1 + term2
	}

	// 3. 生成光滑曲线上的点
	result := make([]Point, num)
	for idx := 0; idx < num; idx++ {
		t := float64(idx) / float64(num-1) // t ∈ [0,1]
		var x, y float64
		for i := 0; i < n; i++ {
			b := basis(i, degree, t)
			x += points[i].X * b
			y += points[i].Y * b
		}
		result[idx] = Point{X: x, Y: y}
	}
	return result, nil
}
func BSplineFit(x, y []float64, degree, num int) (outx, outy []float64, er error) {
	n := len(x)
	if n < degree+1 {
		return nil, nil, fmt.Errorf("控制点数量需≥阶数+1, 当前n=%d, degree=%d", n, degree)
	}
	if num < 2 {
		return nil, nil, fmt.Errorf("生成点数量需≥2")
	}
	// 1. 构造节点向量（均匀B样条）
	m := n + degree + 1
	knots := make([]float64, m)
	for i := 0; i < m; i++ {
		if i <= degree {
			knots[i] = 0
		} else if i > degree && i < n {
			knots[i] = float64(i-degree) / float64(n-degree)
		} else {
			knots[i] = 1
		}
	}

	// 2. 计算基函数值（德布尔-考克斯算法）
	var basis func(i, k int, t float64) float64
	basis = func(i, k int, t float64) float64 {
		if k == 0 {
			if knots[i] <= t && t < knots[i+1] {
				return 1.0
			}
			return 0.0
		}
		den1 := knots[i+k] - knots[i]
		term1 := 0.0
		if den1 != 0 {
			term1 = (t - knots[i]) / den1 * basis(i, k-1, t)
		}

		den2 := knots[i+k+1] - knots[i+1]
		term2 := 0.0
		if den2 != 0 {
			term2 = (knots[i+k+1] - t) / den2 * basis(i+1, k-1, t)
		}
		return term1 + term2
	}

	// 3. 生成光滑曲线上的点
	outx = make([]float64, num)
	outy = make([]float64, num)
	for idx := 0; idx < num; idx++ {
		t := float64(idx) / float64(num-1) // t ∈ [0,1]
		var x1, y1 float64
		for i := 0; i < n; i++ {
			b := basis(i, degree, t)
			x1 += x[i] * b
			y1 += y[i] * b
		}
		outx[idx] = x1
		outy[idx] = y1
	}
	return outx, outy, nil
}

// 2D坐标结构体
type Point2D struct {
	X, Y float64
}

// 3D坐标结构体
type Point3D struct {
	X, Y, Z float64
}

// 2D路径放样：输入原始点集+放样间隔，返回放样点集
func LoftPoints2D(original []Point2D, interval float64) []Point2D {
	if len(original) < 2 || interval <= 0 {
		return original // 点太少或间隔非法，返回原数据
	}

	var loft []Point2D
	totalLen := 0.0                                // 路径总长度
	segLens := make([]float64, 0, len(original)-1) // 每段长度

	// 1. 计算每段长度和总长度
	for i := 0; i < len(original)-1; i++ {
		dx := original[i+1].X - original[i].X
		dy := original[i+1].Y - original[i].Y
		segLen := math.Hypot(dx, dy)
		segLens = append(segLens, segLen)
		totalLen += segLen
	}

	// 2. 生成放样点（从起点开始，按间隔步进）
	currentPos := 0.0
	loft = append(loft, original[0]) // 加入起点

	for currentPos < totalLen-interval/10 { // 避免浮点误差漏终点
		currentPos += interval
		// 找到当前位置所在的线段
		segIdx := 0
		remain := currentPos
		for segIdx < len(segLens) && remain > segLens[segIdx] {
			remain -= segLens[segIdx]
			segIdx++
		}
		// 线段首尾点
		p1 := original[segIdx]
		p2 := original[segIdx+1]
		// 插值比例
		ratio := remain / segLens[segIdx]
		// 生成放样点
		loftPt := Point2D{
			X: p1.X + (p2.X-p1.X)*ratio,
			Y: p1.Y + (p2.Y-p1.Y)*ratio,
		}
		loft = append(loft, loftPt)
	}

	// 3. 加入终点（确保必含）
	loft = append(loft, original[len(original)-1])
	return loft
}

// 3D路径放样：逻辑同2D，多Z轴
func LoftPoints3D(original []Point3D, interval float64) []Point3D {
	if len(original) < 2 || interval <= 0 {
		return original
	}

	var loft []Point3D
	totalLen := 0.0
	segLens := make([]float64, 0, len(original)-1)

	// 计算每段长度
	for i := 0; i < len(original)-1; i++ {
		dx := original[i+1].X - original[i].X
		dy := original[i+1].Y - original[i].Y
		dz := original[i+1].Z - original[i].Z
		segLen := math.Sqrt(dx*dx + dy*dy + dz*dz)
		segLens = append(segLens, segLen)
		totalLen += segLen
	}

	// 生成放样点
	currentPos := 0.0
	loft = append(loft, original[0])
	for currentPos < totalLen-interval/10 {
		currentPos += interval
		segIdx, remain := 0, currentPos
		for segIdx < len(segLens) && remain > segLens[segIdx] {
			remain -= segLens[segIdx]
			segIdx++
		}
		p1, p2 := original[segIdx], original[segIdx+1]
		ratio := remain / segLens[segIdx]
		loftPt := Point3D{
			X: p1.X + (p2.X-p1.X)*ratio,
			Y: p1.Y + (p2.Y-p1.Y)*ratio,
			Z: p1.Z + (p2.Z-p1.Z)*ratio,
		}
		loft = append(loft, loftPt)
	}
	loft = append(loft, original[len(original)-1])
	return loft
}

// 计算总体方差
func PupulationVariance[T Float](items []T, out_pv, out_num, out_sqare_sum, out_sum_result *T) {
	n := len(items)
	if out_num != nil {
		n += int(*out_num)
	}
	for _, it := range items {
		*out_sqare_sum += it * it
		*out_sum_result += it
		*out_num += 1
	}
	*out_pv = ((*out_num)*(*out_sqare_sum) - (*out_sum_result)*(*out_sum_result)) / ((*out_num) * (*out_num))
}

// 计算样本方差
func SampleVariance[T Float](items []T, out_pv, out_num, out_sqare_sum, out_sum_result *T) {
	n := len(items)
	if out_num != nil {
		n += int(*out_num)
	}
	for _, it := range items {
		*out_sqare_sum += it * it
		*out_sum_result += it
		*out_num += 1
	}
	*out_pv = ((*out_num)*(*out_sqare_sum) - (*out_sum_result)*(*out_sum_result)) / ((*out_num) * ((*out_num) - 1))
}

func f4sSumLastN(sl []float32, n int) (rl float32) {
	for i := len(sl) - n; i < len(sl); i += 1 {
		rl += sl[i]
	}
	return rl
}

func fsSumLastN(sl []float64, n int) (rl float64) {
	for i := len(sl) - n; i < len(sl); i += 1 {
		rl += sl[i]
	}
	return rl
}

func PcmAmps(pcmvals []int16, insamplerate, outsamplerate int) (amp []float32) {
	//最好保存中间一段特征, 连发音识别更好;
	type WavPoint struct {
		Val  int16
		Side int8
		Pts  []*WavPoint
	}
	var curside *WavPoint
	var sides []*WavPoint
	for i := 0; i < len(pcmvals); i += 1 {
		va := pcmvals[i]
		vp := &WavPoint{Val: va}
		//dpr("vai", vai, "sidepoint", va)
		if curside == nil {
			vp.Side = 0
			curside = vp
		} else if curside.Side == 0 {
			if vp.Val > curside.Val {
				curside.Side = 1
			} else {
				curside.Side = 2
			}
			curside.Pts = append(curside.Pts, vp)
		} else {
			switch curside.Side {
			case 2:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val <= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 1
					//dpr("vai", i, "curside", curside)
				}
			case 1:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val >= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 2
					//dpr("vai", i, "new curside", curside)
				}
			default:
				ppr("不可能没有边类型:", curside.Side)
			}
		}
		if i == len(pcmvals)-1 {
			sides = append(sides, curside)
		}
	}
	pts := []Point{}
	sampn := 0
	for _, si := range sides {
		switch si.Side {
		case 1:
			pt := Point{}
			pt.X = float64(sampn)
			pt.Y = float64(si.Val)
			pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		case 2:
			pt := Point{}
			pt.X = float64(sampn)
			pt.Y = float64(si.Val)
			pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		default:
			ppr("error")
		}
	}
	num := int(f(outsamplerate) * (f(len(pcmvals)) * f(1) / f(insamplerate)))
	amppts, _ := BSplineFitP(pts, 3, num)
	for _, am := range amppts {
		amp = append(amp, float32(am.Y)/32767)
	}
	return amp
}

func PcmAmpsUp(pcmvals []int16, insamplerate, outsamplerate int) (amp []float32) {
	//最好保存中间一段特征, 连发音识别更好;
	type WavPoint struct {
		Val  int16
		Side int8
		Pts  []*WavPoint
	}
	var curside *WavPoint
	var sides []*WavPoint
	for i := 0; i < len(pcmvals); i += 1 {
		va := pcmvals[i]
		vp := &WavPoint{Val: va}
		//dpr("vai", vai, "sidepoint", va)
		if curside == nil {
			vp.Side = 0
			curside = vp
		} else if curside.Side == 0 {
			if vp.Val > curside.Val {
				curside.Side = 1
			} else {
				curside.Side = 2
			}
			curside.Pts = append(curside.Pts, vp)
		} else {
			switch curside.Side {
			case 2:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val <= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 1
					//dpr("vai", i, "curside", curside)
				}
			case 1:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val >= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 2
					//dpr("vai", i, "new curside", curside)
				}
			default:
				ppr("不可能没有边类型:", curside.Side)
			}
		}
		if i == len(pcmvals)-1 {
			sides = append(sides, curside)
		}
	}
	pts := []Point{}
	sampn := 0
	for _, si := range sides {
		switch si.Side {
		case 1:
			// pt := Point{}
			// pt.X = float64(sampn)
			// pt.Y = float64(si.Val)
			// pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		case 2:
			pt := Point{}
			pt.X = float64(sampn)
			pt.Y = float64(si.Val)
			pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		default:
			//ppr("error")
		}
	}
	num := int(f(outsamplerate) * (f(len(pcmvals)) * f(1) / f(insamplerate)))
	amppts, _ := BSplineFitP(pts, 3, num)
	for _, am := range amppts {
		amp = append(amp, float32(am.Y)/32767)
	}
	return amp
}

func PcmAmpsDown(pcmvals []int16, insamplerate, outsamplerate int) (amp []float32) {
	//最好保存中间一段特征, 连发音识别更好;
	type WavPoint struct {
		Val  int16
		Side int8
		Pts  []*WavPoint
	}
	var curside *WavPoint
	var sides []*WavPoint
	for i := 0; i < len(pcmvals); i += 1 {
		va := pcmvals[i]
		vp := &WavPoint{Val: va}
		//dpr("vai", vai, "sidepoint", va)
		if curside == nil {
			vp.Side = 0
			curside = vp
		} else if curside.Side == 0 {
			if vp.Val > curside.Val {
				curside.Side = 1
			} else {
				curside.Side = 2
			}
			curside.Pts = append(curside.Pts, vp)
		} else {
			switch curside.Side {
			case 2:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val <= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 1
					//dpr("vai", i, "curside", curside)
				}
			case 1:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val >= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 2
					//dpr("vai", i, "new curside", curside)
				}
			default:
				ppr("不可能没有边类型:", curside.Side)
			}
		}
		if i == len(pcmvals)-1 {
			sides = append(sides, curside)
		}
	}
	pts := []Point{}
	sampn := 0
	for _, si := range sides {
		switch si.Side {
		case 1:
			pt := Point{}
			pt.X = float64(sampn)
			pt.Y = float64(si.Val)
			pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		case 2:
			// pt := Point{}
			// pt.X = float64(sampn)
			// pt.Y = float64(si.Val)
			// pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		default:
			//ppr("error")
		}
	}
	num := int(f(outsamplerate) * (f(len(pcmvals)) * f(1) / f(insamplerate)))
	amppts, _ := BSplineFitP(pts, 3, num)
	for _, am := range amppts {
		amp = append(amp, float32(am.Y)/32767)
	}
	return amp
}

// PcmFreqAmp 音频频率分量结构
type PcmFreqAmp struct {
	Frequency float64 // 频率(Hz)
	Amplitude float64 // 幅值(归一化后)
}

// ExtractAudioAllFrequencies 从PCM音频数据提取所有有效频率
// 参数:
//
//	pcmData: 16bit单声道PCM数据(int16切片)
//	sampleRate: 音频采样频率(Hz)
//	threshold: 幅值阈值(0~1, 过滤噪声, 建议0.05)
//
// 返回:
//
//	[]PcmFreqAmp: 所有有效频率分量(按幅值降序)
//	error: 错误信息
func PcmFreqs(pcmData []int16, sampleRate int, threshold float64) (freqamp []PcmFreqAmp, er error) {
	// 1. 输入校验
	if len(pcmData) == 0 {
		return nil, fmt.Errorf("pcm数据不能为空")
	}
	if sampleRate <= 0 {
		return nil, fmt.Errorf("采样频率必须大于0")
	}
	if threshold < 0 || threshold > 1 {
		return nil, fmt.Errorf("阈值需在0~1之间")
	}

	// 2. 预处理: 16bit PCM转归一化float64
	n := len(pcmData)
	floatData := make([]float64, n)
	for i := 0; i < n; i++ {
		// 16bit PCM范围: -32768~32767, 归一化到-1~1
		floatData[i] = float64(pcmData[i]) / 32768.0
	}

	// 3. 补零到最近的2的幂, 提升FFT效率
	fftLen := 1
	for fftLen < n {
		fftLen <<= 1
	}
	fft := fourier.NewFFT(fftLen)

	// 4. 构造复数输入(虚部为0)
	complexData1 := make([]float64, fftLen)
	for i := 0; i < n; i++ {
		complexData1[i] = floatData[i]
	}

	// 5. 执行FFT变换
	complexData := fft.Coefficients(nil, complexData1)

	// 6. 计算频率和幅值, 提取有效分量
	halfLen := fftLen / 2
	var components []PcmFreqAmp
	maxAmp := 0.0

	// 遍历前半段频率(奈奎斯特频率内)
	for k := 0; k < halfLen; k++ {
		// 计算幅值: 2*|X[k]|/N (k=0直流分量除外, 此处简化统一计算)
		amp := 2 * math.Abs(real(complexData[k])) / float64(fftLen)
		// 计算对应频率
		freq := float64(k) * float64(sampleRate) / float64(fftLen)

		// 记录最大幅值(用于阈值过滤)
		if amp > maxAmp {
			maxAmp = amp
		}
		components = append(components, PcmFreqAmp{
			Frequency: freq,
			Amplitude: amp,
		})
	}

	// 7. 过滤低幅值噪声, 按幅值降序排序
	var result []PcmFreqAmp
	for _, comp := range components {
		if comp.Amplitude >= maxAmp*threshold && comp.Frequency > 0 {
			result = append(result, comp)
		}
	}
	// 冒泡排序(降序)
	for i := 0; i < len(result)-1; i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].Amplitude > result[i].Amplitude {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result, nil
}

// PcmResample 线性插值重采样 16bit 单声道 PCM
// inData: 输入 PCM 数据
// inSampleRate: 输入采样率;如果是重新放样=len(inData)*outSampleRate/len(outpcm)
// outSampleRate: 输出采样率
// 返回: 重采样后的 PCM 数据
func PcmResample(inData []int16, inSampleRate, outSampleRate int) (outpcm []int16) {
	if inSampleRate == outSampleRate {
		return inData
	}

	// 计算重采样比例
	ratio := float64(inSampleRate) / float64(outSampleRate)
	outLen := int(float64(len(inData)) / ratio)
	outData := make([]int16, outLen)

	for i := 0; i < outLen; i++ {
		// 计算在原数据中的位置
		pos := float64(i) * ratio
		// 取整数部分和小数部分
		idx := int(pos)
		frac := pos - float64(idx)

		if idx >= len(inData)-1 {
			outData[i] = inData[len(inData)-1]
			continue
		}

		// 线性插值计算采样值
		val := (1-frac)*float64(inData[idx]) + frac*float64(inData[idx+1])
		outData[i] = int16(val)
	}

	return outData
}

func Pcmz(pcm []int16) (z []byte) {
	for _, pc := range pcm {
		z = append(z, u2lez(pc)...)
	}
	return z
}

func zPcm(pcmz []byte) (pcm []int16) {
	for i := 0; i < len(pcmz); i += 2 {
		pcm = append(pcm, d2(zleu2(pcmz[i:i+2])))
	}
	return pcm
}

func FreqsSimilar(freqamp []PcmFreqAmp) (newfreqamp []PcmFreqAmp) {
	sumitems := make(map[float64][]float64) //sum items
	for _, fa := range freqamp {
		sumitems[fa.Frequency] = []float64{fa.Amplitude, 1}
	}
	for {
		bchange := false
		sumitems3 := make(map[float64][]float64) //sum items
		did := make(map[float64]bool)
		for sum, items := range sumitems {
			if did[sum] {
				continue
			}
			avg := sum / items[1]
			did[sum] = true
			for sum1, items1 := range sumitems {
				if sum1 == sum {
					continue
				}
				avg1 := sum1 / items1[1]
				if avg >= avg1-avg1*10/100 && avg <= avg1+avg1*10/100 {
					did[sum1] = true
					items[1] += items1[1]
					sum += sum1
					if items1[0] > items[0] {
						items[0] = items1[0]
					}
					avg = sum / items[1]
					bchange = true
				}
			}
			sumitems3[sum] = []float64{items[0], items[1]}
		}
		//dpr("sumitems3", sumitems3)
		clear(sumitems)
		for k, v := range sumitems3 {
			sumitems[k] = v
		}
		if bchange == false {
			break
		}
	}
	fftreco := []PcmFreqAmp{}
	for sum, items := range sumitems {
		fftreco = append(fftreco, PcmFreqAmp{Frequency: float64(sum) / items[1], Amplitude: f(items[0])})
	}
	return fftreco
}

// 全局常量：音频基础参数
const (
	PCM16Max = 32767.0
	PCM16Min = -32768.0
)

// NotchFilter 二阶IIR陷波滤波器结构体（存储系数和延迟缓存）
type NotchFilter struct {
	// 滤波器系数
	a0, a1, a2 float64
	b1, b2     float64
	// 延迟缓存：x[n-1], x[n-2], y[n-1], y[n-2]
	x1, x2, y1, y2 float64
}

// NewNotchFilter 创建陷波滤波器实例
// fs: 采样率(Hz), f0: 待滤除的中心频率(Hz), Q: 品质因数（越大，滤波越精准）
func NewNotchFilter(fs, f0, Q float64) *NotchFilter {
	nf := &NotchFilter{}
	if fs <= 0 || f0 <= 0 || f0 >= fs/2 || Q <= 0 {
		return nf // 参数非法，返回空滤波器
	}

	// 计算核心参数
	omega0 := 2 * math.Pi * f0 / fs // 归一化角频率
	tanOmega := math.Tan(omega0 / 2)
	alpha := tanOmega / Q

	// 计算滤波器系数
	nf.a0 = 1.0
	nf.a1 = -2 * math.Cos(omega0)
	nf.a2 = 1.0
	nf.b1 = -2 * math.Cos(omega0) / (1 + alpha)
	nf.b2 = (1 - alpha) / (1 + alpha)

	return nf
}

// Process 单样本滤波（流式处理，逐点计算，适合实时音频）
// x: 当前输入样本（归一化到[-1,1]的float64）
// 返回：滤波后的输出样本（归一化到[-1,1]）
func (nf *NotchFilter) Process(x float64) float64 {
	// 二阶IIR差分方程：y[n] = a0x[n] +a1x[n-1]+a2x[n-2] -b1y[n-1] -b2y[n-2]
	y := nf.a0*x + nf.a1*nf.x1 + nf.a2*nf.x2 - nf.b1*nf.y1 - nf.b2*nf.y2

	// 更新延迟缓存：后移一位
	nf.x2 = nf.x1
	nf.x1 = x
	nf.y2 = nf.y1
	nf.y1 = y

	return y
}

// ProcessPCM 处理16bit单声道PCM数据（批量滤波，适合离线音频）
// pcm: 原始16bit PCM数据
// 返回：滤波后的16bit PCM数据
func (nf *NotchFilter) ProcessPCM(pcm []int16) []int16 {
	if len(pcm) == 0 {
		return nil
	}
	out := make([]int16, len(pcm))
	for i, val := range pcm {
		// 16bit PCM转归一化float64（[-1,1]）
		x := float64(val) / PCM16Max
		// 滤波
		y := nf.Process(x)
		// 限幅+转回16bit PCM
		if y > 1.0 {
			y = 1.0
		} else if y < -1.0 {
			y = -1.0
		}
		out[i] = int16(y * PCM16Max)
	}
	return out
}

// 滤除PCM种指定频率
// samplerate 采样率16kHz
// filtfreq 待滤除的噪声频率：50Hz工频
// Q 品质因数，越大滤波越精准
func PcmFilt1Freq(inpcm []int16, samplerate int, filtfreq, Q float64) (outpcm []int16) {
	// 1. 音频参数
	//duration := f(len(pcmvals))*(1.0/f(samplerate)) // 音频时长1秒
	//pointNum := int(samplerate * duration)

	// 2. 创建陷波滤波器
	notchFilter := NewNotchFilter(f(samplerate), f(filtfreq), Q)
	if notchFilter.a0 == 0 {
		wpr("滤波器参数非法")
		return nil
	}

	// // 3. 生成测试信号：200Hz有效信号 + 50Hz噪声（模拟发动机工频干扰）
	// rawPCM := make([]int16, pointNum)
	// for i := 0; i < pointNum; i++ {
	// 	t := float64(i) / fs
	// 	usefulSignal := 0.5 * math.Sin(2*math.Pi*200*t) // 200Hz有效信号
	// 	noiseSignal := 0.3 * math.Sin(2*math.Pi*50*t)   // 50Hz噪声信号
	// 	total := usefulSignal + noiseSignal
	// 	rawPCM[i] = int16(total * PCM16Max)
	// }

	// 4. 滤除50Hz噪声
	denoisedPCM := notchFilter.ProcessPCM(inpcm)
	return denoisedPCM
}

// BandPassFilter 二阶IIR带通滤波器（实时流式处理）
// 仅保留[FL, FH]频段的信号，滤除所有频段外的频率
type BandPassFilter struct {
	fs, fl, fh, Q float64 // 采样率、通带下限、通带上限、品质因数
	a0, a1, a2    float64 // 输入系数
	b1, b2        float64 // 输出系数
	x1, x2        float64 // 输入延迟缓存
	y1, y2        float64 // 输出延迟缓存
	initialized   bool    // 初始化标记
}

// NewBandPassFilter 创建带通滤波器实例
// fs: 采样率(Hz)
// fl: 通带下限频率(Hz)，必须>0且<fh
// fh: 通带上限频率(Hz)，必须<fs/2（奈奎斯特频率）
// Q: 品质因数，Q越大通带越窄，推荐0.5~5.0
func NewBandPassFilter(fs, fl, fh, Q float64) *BandPassFilter {
	bpf := &BandPassFilter{
		fs: fs,
		fl: fl,
		fh: fh,
		Q:  Q,
	}
	// 参数合法性校验
	if fs <= 0 || fl <= 0 || fh >= fs/2 || fl >= fh || Q <= 0 {
		return bpf
	}
	// 计算滤波器系数
	bpf.calcCoefficients()
	bpf.initialized = true
	return bpf
}

// calcCoefficients 计算二阶IIR带通滤波器核心系数
func (bpf *BandPassFilter) calcCoefficients() {
	// 归一化角频率
	omegaL := 2 * math.Pi * bpf.fl / bpf.fs
	omegaH := 2 * math.Pi * bpf.fh / bpf.fs
	omega0 := math.Sqrt(omegaL * omegaH) // 中心角频率
	bandwidth := omegaH - omegaL         // 带宽
	alpha := math.Sin(bandwidth) / (2 * bpf.Q)

	// 计算系数
	cos0 := math.Cos(omega0)
	bpf.a0 = alpha
	bpf.a1 = 0
	bpf.a2 = -alpha
	bpf.b1 = -2 * cos0
	bpf.b2 = 1 - alpha
}

// Reset 重置滤波器延迟缓存，处理新信号流时调用
func (bpf *BandPassFilter) Reset() {
	bpf.x1, bpf.x2 = 0, 0
	bpf.y1, bpf.y2 = 0, 0
}

// ProcessSample 流式处理单个样本（输入：归一化[-1,1]的float64）
// 适合实时音频流（麦克风/传感器实时采集）
func (bpf *BandPassFilter) ProcessSample(x float64) float64 {
	if !bpf.initialized {
		return x
	}
	// 二阶IIR带通核心差分方程
	y := bpf.a0*x + bpf.a1*bpf.x1 + bpf.a2*bpf.x2 - bpf.b1*bpf.y1 - bpf.b2*bpf.y2

	// 更新延迟缓存（后移一位）
	bpf.x2 = bpf.x1
	bpf.x1 = x
	bpf.y2 = bpf.y1
	bpf.y1 = y

	return y
}

// ProcessPCM16 批量处理16bit单声道PCM数据，返回滤波后的PCM数据
func (bpf *BandPassFilter) ProcessPCM16(pcm []int16) []int16 {
	if len(pcm) == 0 || !bpf.initialized {
		return pcm
	}
	out := make([]int16, len(pcm))
	bpf.Reset() // 处理新数据前重置缓存
	for i, val := range pcm {
		// 16bit PCM转归一化float64
		x := float64(val) / PCM16Max
		// 带通滤波
		y := bpf.ProcessSample(x)
		// 限幅防止溢出，转回PCM16
		y = math.Max(math.Min(y, 1.0), -1.0)
		out[i] = int16(y * PCM16Max)
	}
	return out
}

// FreqDomainBandPass 频域带通滤波（高精度离线处理）
// 仅保留[fl, fh]频段，滤除所有频段外的频率，精度高于IIR
// pcm: 原始16bit PCM数据
// fs: 采样率
// fl: 通带下限
// fh: 通带上限
func FreqDomainBandPass(pcm []int16, fs, fl, fh float64) []int16 {
	if len(pcm) == 0 || fl <= 0 || fh >= fs/2 || fl >= fh {
		return pcm
	}

	// 1. PCM16转归一化float64
	floatData := make([]float64, len(pcm))
	for i, val := range pcm {
		floatData[i] = float64(val) / PCM16Max
	}

	// 2. 补零到2的幂，保证FFT效率
	fftLen := 1
	for fftLen < len(floatData) {
		fftLen <<= 1
	}
	complexData1 := make([]float64, fftLen)
	for i := range floatData {
		complexData1[i] = floatData[i]
	}

	// 3. FFT将时域转频域
	fft := fourier.NewFFT(fftLen)
	complexData := fft.Coefficients(nil, complexData1)

	// 4. 频域带通：仅保留[fl, fh]对应的频域分量，其余置0
	flIndex := int(fl * float64(fftLen) / fs) // 下限频率索引
	fhIndex := int(fh * float64(fftLen) / fs) // 上限频率索引
	// 正频率段：仅保留[flIndex, fhIndex]，其余置0
	for k := 0; k < fftLen/2; k++ {
		if k < flIndex || k > fhIndex {
			complexData[k] = 0
		}
	}
	// 负频率段（共轭对称）：仅保留对应区间，其余置0
	for k := fftLen / 2; k < fftLen; k++ {
		mirrorK := fftLen - k
		if mirrorK < flIndex || mirrorK > fhIndex {
			if k < len(complexData) {
				complexData[k] = 0
			}
		}
	}

	// 5. IFFT频域转回时域
	complexData2 := fft.Sequence(nil, complexData)

	// 6. 还原时域数据并归一化
	for i := range floatData {
		floatData[i] = complexData2[i] / float64(fftLen)
	}

	// 7. float64转回PCM16
	out := make([]int16, len(pcm))
	for i, val := range floatData {
		val = math.Max(math.Min(val, 1.0), -1.0)
		out[i] = int16(val * PCM16Max)
	}
	return out
}

func Imin(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// 按照带宽滤波
// samplerate 采样率16kHz（语音处理标准）
// freqlow 通带下限：300Hz
// freqhi 通带上限：3400Hz
// Q 品质因数=1.0
func PcmFiltBand(inpcm []int16, samplerate int, freqlow, freqhigh, Q float64) (outpcm []int16) {
	// 核心参数配置（人声带通滤波）
	//duration := f(len(pcmvals))*(1.0/f(samplerate)) // 测试信号时长1秒
	//pointNum := int(f(samplerate) * duration)

	// // 生成带噪测试信号：2000Hz人声核心信号 + 50Hz低频噪声 + 5000Hz高频噪声
	// rawPCM := make([]int16, pointNum)
	// for i := 0; i < pointNum; i++ {
	// 	t := float64(i) / fs
	// 	usefulSignal := 0.5 * math.Sin(2*math.Pi*2000*t)  // 2000Hz有效人声
	// 	lowFreqNoise := 0.2 * math.Sin(2*math.Pi*50*t)    // 50Hz低频噪声（被滤除）
	// 	highFreqNoise := 0.2 * math.Sin(2*math.Pi*5000*t) //5000Hz高频噪声（被滤除）
	// 	total := usefulSignal + lowFreqNoise + highFreqNoise
	// 	rawPCM[i] = int16(total * PCM16Max)
	// }
	// fmt.Printf("原始带噪PCM数据长度：%d\n", len(rawPCM))

	// 场景1：实时流式带通滤波（IIR，适合麦克风实时输入）
	//bpf := NewBandPassFilter(samplerate, freqlow, freqhigh, Q)
	//denoisedIIR := bpf.ProcessPCM16(inpcm)
	//fmt.Println("IIR实时带通滤波完成，已滤除300Hz以下和3400Hz以上频率")

	// 场景2：频域高精度带通滤波（离线，适合音频文件处理）
	denoisedFreq := FreqDomainBandPass(inpcm, f(samplerate), freqlow, freqhigh)
	fmt.Println("频域高精度带通滤波完成")
	return denoisedFreq
}

// LinearFit 线性拟合，输入x、y点集，返回斜率k、截距b
func LinearFit(x, y []float64) (k, b float64, err error) {
	n := len(x)
	if n != len(y) || n < 2 {
		return 0, 0, fmt.Errorf("x和y长度需相等且不少于2")
	}

	var sumX, sumY, sumXY, sumX2 float64
	for i := 0; i < n; i++ {
		sumX += x[i]
		sumY += y[i]
		sumXY += x[i] * y[i]
		sumX2 += x[i] * x[i]
	}

	denominator := float64(n)*sumX2 - sumX*sumX
	if math.Abs(denominator) < 1e-10 {
		return 0, 0, fmt.Errorf("x点集近似重合，无法拟合")
	}

	k = (float64(n)*sumXY - sumX*sumY) / denominator
	b = (sumY*sumX2 - sumX*sumXY) / denominator
	return k, b, nil
}

// PolyFit 多项式拟合，输入x、y点集和多项式阶数order，返回系数切片a（a[0]是常数项）
func PolyFit(x, y []float64, order int) ([]float64, error) {
	n := len(x)
	if n != len(y) || n < order+1 || order < 1 {
		return nil, fmt.Errorf("x、y长度需≥order+1，且order≥1")
	}
	// 构建增广矩阵
	m := order + 1
	mat := make([][]float64, m)
	for i := range mat {
		mat[i] = make([]float64, m+1)
	}
	// 计算矩阵元素
	for i := 0; i < m; i++ {
		for j := 0; j < m; j++ {
			for k := 0; k < n; k++ {
				mat[i][j] += math.Pow(x[k], float64(i+j))
			}
		}
		for k := 0; k < n; k++ {
			mat[i][m] += y[k] * math.Pow(x[k], float64(i))
		}
	}
	// 高斯消元求解线性方程组
	coeff := gaussElimination(mat)
	return coeff, nil
}

// gaussElimination 高斯消元法解线性方程组 Ax = B
func gaussElimination(mat [][]float64) []float64 {
	m := len(mat)
	for i := 0; i < m; i++ {
		// 找主元
		pivot := i
		for j := i; j < m; j++ {
			if math.Abs(mat[j][i]) > math.Abs(mat[pivot][i]) {
				pivot = j
			}
		}
		mat[i], mat[pivot] = mat[pivot], mat[i]
		// 归一化主元行
		div := mat[i][i]
		for j := i; j <= m; j++ {
			mat[i][j] /= div
		}

		// 消去其他行
		for j := 0; j < m; j++ {
			if j != i && math.Abs(mat[j][i]) > 1e-10 {
				factor := mat[j][i]
				for k := i; k <= m; k++ {
					mat[j][k] -= factor * mat[i][k]
				}
			}
		}
	}
	// 提取系数
	coeff := make([]float64, m)
	for i := 0; i < m; i++ {
		coeff[i] = mat[i][m]
	}
	return coeff
}

func ndd(n any) dd {
	switch a := n.(type) {
	case int:
		return dd(a)
	case int8:
		return dd(a)
	case int16:
		return dd(a)
	case int32:
		return dd(a)
	case int64:
		return dd(a)
	case uint:
		return dd(a)
	case uint8:
		return dd(a)
	case uint16:
		return dd(a)
	case uint32:
		return dd(a)
	case uint64:
		return dd(a)
	case float32:
		return dd(a)
	case float64:
		return dd(a)
	case bool:
		if a {
			return dd(1)
		}
	case string:
		switch a {
		case "true":
			return dd(1)
		case "false":
			return dd(0)
		default:
			return sdd(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return dd(1)
		case "false":
			return dd(0)
		default:
			return zdd(a)
		}
	}
	return 0
}

func nd2(n any) d2 {
	switch a := n.(type) {
	case int:
		return d2(a)
	case int8:
		return d2(a)
	case int16:
		return d2(a)
	case int32:
		return d2(a)
	case int64:
		return d2(a)
	case uint:
		return d2(a)
	case uint8:
		return d2(a)
	case uint16:
		return d2(a)
	case uint32:
		return d2(a)
	case uint64:
		return d2(a)
	case float32:
		return d2(a)
	case float64:
		return d2(a)
	case bool:
		if a {
			return d2(1)
		}
	case string:
		switch a {
		case "true":
			return d2(1)
		case "false":
			return d2(0)
		default:
			sd2(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return d2(1)
		case "false":
			return d2(0)
		default:
			zd2(a)
		}
	}
	return 0
}

func nd4(n any) d4 {
	switch a := n.(type) {
	case int:
		return d4(a)
	case int8:
		return d4(a)
	case int16:
		return d4(a)
	case int32:
		return d4(a)
	case int64:
		return d4(a)
	case uint:
		return d4(a)
	case uint8:
		return d4(a)
	case uint16:
		return d4(a)
	case uint32:
		return d4(a)
	case uint64:
		return d4(a)
	case float32:
		return d4(a)
	case float64:
		return d4(a)
	case bool:
		if a {
			return d4(1)
		}
	case string:
		switch a {
		case "true":
			return d4(1)
		case "false":
			return d4(0)
		default:
			sd4(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return d4(1)
		case "false":
			return d4(0)
		default:
			zd4(a)
		}
	}
	return 0
}

func nd(n any) d {
	switch a := n.(type) {
	case int:
		return d(a)
	case int8:
		return d(a)
	case int16:
		return d(a)
	case int32:
		return d(a)
	case int64:
		return d(a)
	case uint:
		return d(a)
	case uint8:
		return d(a)
	case uint16:
		return d(a)
	case uint32:
		return d(a)
	case uint64:
		return d(a)
	case float32:
		return d(a)
	case float64:
		return d(a)
	case bool:
		if a {
			return d(1)
		}
	case string:
		switch a {
		case "true":
			return d(1)
		case "false":
			return d(0)
		default:
			sd(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return d(1)
		case "false":
			return d(0)
		default:
			zd(a)
		}
	}
	return 0
}

func nuu(n any) uu {
	switch a := n.(type) {
	case int:
		return uu(a)
	case int8:
		return uu(a)
	case int16:
		return uu(a)
	case int32:
		return uu(a)
	case int64:
		return uu(a)
	case uint:
		return uu(a)
	case uint8:
		return uu(a)
	case uint16:
		return uu(a)
	case uint32:
		return uu(a)
	case uint64:
		return uu(a)
	case float32:
		return uu(a)
	case float64:
		return uu(a)
	case bool:
		if a {
			return uu(1)
		}
	case string:
		switch a {
		case "true":
			return uu(1)
		case "false":
			return uu(0)
		default:
			suu(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return uu(1)
		case "false":
			return uu(0)
		default:
			zuu(a)
		}
	}
	return 0
}

func nu2(n any) u2 {
	switch a := n.(type) {
	case int:
		return u2(a)
	case int8:
		return u2(a)
	case int16:
		return u2(a)
	case int32:
		return u2(a)
	case int64:
		return u2(a)
	case uint:
		return u2(a)
	case uint8:
		return u2(a)
	case uint16:
		return u2(a)
	case uint32:
		return u2(a)
	case uint64:
		return u2(a)
	case float32:
		return u2(a)
	case float64:
		return u2(a)
	case bool:
		if a {
			return u2(1)
		}
	case string:
		switch a {
		case "true":
			return u2(1)
		case "false":
			return u2(0)
		default:
			su2(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return u2(1)
		case "false":
			return u2(0)
		default:
			zu2(a)
		}
	}
	return 0
}

func nu4(n any) u4 {
	switch a := n.(type) {
	case int:
		return u4(a)
	case int8:
		return u4(a)
	case int16:
		return u4(a)
	case int32:
		return u4(a)
	case int64:
		return u4(a)
	case uint:
		return u4(a)
	case uint8:
		return u4(a)
	case uint16:
		return u4(a)
	case uint32:
		return u4(a)
	case uint64:
		return u4(a)
	case float32:
		return u4(a)
	case float64:
		return u4(a)
	case bool:
		if a {
			return u4(1)
		}
	case string:
		switch a {
		case "true":
			return u4(1)
		case "false":
			return u4(0)
		default:
			su4(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return u4(1)
		case "false":
			return u4(0)
		default:
			zu4(a)
		}
	}
	return 0
}

func nu(n any) u {
	switch a := n.(type) {
	case int:
		return u(a)
	case int8:
		return u(a)
	case int16:
		return u(a)
	case int32:
		return u(a)
	case int64:
		return u(a)
	case uint:
		return u(a)
	case uint8:
		return u(a)
	case uint16:
		return u(a)
	case uint32:
		return u(a)
	case uint64:
		return u(a)
	case float32:
		return u(a)
	case float64:
		return u(a)
	case bool:
		if a {
			return u(1)
		}
	case string:
		switch a {
		case "true":
			return u(1)
		case "false":
			return u(0)
		default:
			su(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return u(1)
		case "false":
			return u(0)
		default:
			zu(a)
		}
	}
	return 0
}

func nF(n any) f {
	switch a := n.(type) {
	case int:
		return f(a)
	case int8:
		return f(a)
	case int16:
		return f(a)
	case int32:
		return f(a)
	case int64:
		return f(a)
	case uint:
		return f(a)
	case uint8:
		return f(a)
	case uint16:
		return f(a)
	case uint32:
		return f(a)
	case uint64:
		return f(a)
	case float32:
		return f(a)
	case float64:
		return f(a)
	case bool:
		if a {
			return f(1)
		}
	case string:
		switch a {
		case "true":
			return f(1)
		case "false":
			return f(0)
		default:
			sf(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return f(1)
		case "false":
			return f(0)
		default:
			zf(a)
		}
	}
	return 0
}

func nf4(n any) f4 {
	switch a := n.(type) {
	case int:
		return f4(a)
	case int8:
		return f4(a)
	case int16:
		return f4(a)
	case int32:
		return f4(a)
	case int64:
		return f4(a)
	case uint:
		return f4(a)
	case uint8:
		return f4(a)
	case uint16:
		return f4(a)
	case uint32:
		return f4(a)
	case uint64:
		return f4(a)
	case float32:
		return f4(a)
	case float64:
		return f4(a)
	case bool:
		if a {
			return f4(1)
		}
	case string:
		switch a {
		case "true":
			return f4(1)
		case "false":
			return f4(0)
		default:
			sf4(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return f4(1)
		case "false":
			return f4(0)
		default:
			zf4(a)
		}
	}
	return 0
}

func nddd(n any) d {
	switch a := n.(type) {
	case int:
		return d(dd(a))
	case int8:
		return d(dd(a))
	case int16:
		return d(dd(a))
	case int32:
		return d(dd(a))
	case int64:
		return d(dd(a))
	case uint:
		return d(dd(a))
	case uint8:
		return d(dd(a))
	case uint16:
		return d(dd(a))
	case uint32:
		return d(dd(a))
	case uint64:
		return d(dd(a))
	case float32:
		return d(dd(a))
	case float64:
		return d(dd(a))
	case bool:
		if a {
			return d(1)
		}
	case string:
		switch a {
		case "true":
			return d(1)
		case "false":
			return d(0)
		default:
			sd(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return d(1)
		case "false":
			return d(0)
		default:
			zd(a)
		}
	}
	return 0
}

func nd2d(n any) d {
	switch a := n.(type) {
	case int:
		return d(d2(a))
	case int8:
		return d(d2(a))
	case int16:
		return d(d2(a))
	case int32:
		return d(d2(a))
	case int64:
		return d(d2(a))
	case uint:
		return d(d2(a))
	case uint8:
		return d(d2(a))
	case uint16:
		return d(d2(a))
	case uint32:
		return d(d2(a))
	case uint64:
		return d(d2(a))
	case float32:
		return d(d2(a))
	case float64:
		return d(d2(a))
	case bool:
		if a {
			return d(1)
		}
	case string:
		switch a {
		case "true":
			return d(1)
		case "false":
			return d(0)
		default:
			sd(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return d(1)
		case "false":
			return d(0)
		default:
			zd(a)
		}
	}
	return 0
}

func nd4d(n any) d {
	switch a := n.(type) {
	case int:
		return d(d4(a))
	case int8:
		return d(d4(a))
	case int16:
		return d(d4(a))
	case int32:
		return d(d4(a))
	case int64:
		return d(d4(a))
	case uint:
		return d(d4(a))
	case uint8:
		return d(d4(a))
	case uint16:
		return d(d4(a))
	case uint32:
		return d(d4(a))
	case uint64:
		return d(d4(a))
	case float32:
		return d(d4(a))
	case float64:
		return d(d4(a))
	case bool:
		if a {
			return d(1)
		}
	case string:
		switch a {
		case "true":
			return d(1)
		case "false":
			return d(0)
		default:
			return d(sd4(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return d(1)
		case "false":
			return d(0)
		default:
			return d(zd4(a))
		}
	}
	return 0
}

func nuuu(n any) u {
	switch a := n.(type) {
	case int:
		return u(uu(a))
	case int8:
		return u(uu(a))
	case int16:
		return u(uu(a))
	case int32:
		return u(uu(a))
	case int64:
		return u(uu(a))
	case uint:
		return u(uu(a))
	case uint8:
		return u(uu(a))
	case uint16:
		return u(uu(a))
	case uint32:
		return u(uu(a))
	case uint64:
		return u(uu(a))
	case float32:
		return u(uu(a))
	case float64:
		return u(uu(a))
	case bool:
		if a {
			return u(1)
		}
	case string:
		switch a {
		case "true":
			return u(1)
		case "false":
			return u(0)
		default:
			return u(suu(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return u(1)
		case "false":
			return u(0)
		default:
			return u(zuu(a))
		}
	}
	return 0
}

func nu2u(n any) u {
	switch a := n.(type) {
	case int:
		return u(u2(a))
	case int8:
		return u(u2(a))
	case int16:
		return u(u2(a))
	case int32:
		return u(u2(a))
	case int64:
		return u(u2(a))
	case uint:
		return u(u2(a))
	case uint8:
		return u(u2(a))
	case uint16:
		return u(u2(a))
	case uint32:
		return u(u2(a))
	case uint64:
		return u(u2(a))
	case float32:
		return u(u2(a))
	case float64:
		return u(u2(a))
	case bool:
		if a {
			return u(1)
		}
	case string:
		switch a {
		case "true":
			return u(1)
		case "false":
			return u(0)
		default:
			return u(su2(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return u(1)
		case "false":
			return u(0)
		default:
			return u(zu2(a))
		}
	}
	return 0
}

func nu4u(n any) u {
	switch a := n.(type) {
	case int:
		return u(u4(a))
	case int8:
		return u(u4(a))
	case int16:
		return u(u4(a))
	case int32:
		return u(u4(a))
	case int64:
		return u(u4(a))
	case uint:
		return u(u4(a))
	case uint8:
		return u(u4(a))
	case uint16:
		return u(u4(a))
	case uint32:
		return u(u4(a))
	case uint64:
		return u(u4(a))
	case float32:
		return u(u4(a))
	case float64:
		return u(u4(a))
	case bool:
		if a {
			return u(1)
		}
	case string:
		switch a {
		case "true":
			return u(1)
		case "false":
			return u(0)
		default:
			return u(su4(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return u(1)
		case "false":
			return u(0)
		default:
			return u(zu4(a))
		}
	}
	return 0
}

func nf4f(n any) f {
	switch a := n.(type) {
	case int:
		return f(f4(a))
	case int8:
		return f(f4(a))
	case int16:
		return f(f4(a))
	case int32:
		return f(f4(a))
	case int64:
		return f(f4(a))
	case uint:
		return f(f4(a))
	case uint8:
		return f(f4(a))
	case uint16:
		return f(f4(a))
	case uint32:
		return f(f4(a))
	case uint64:
		return f(f4(a))
	case float32:
		return f(f4(a))
	case float64:
		return f(f4(a))
	case bool:
		if a {
			return f(1)
		}
	case string:
		switch a {
		case "true":
			return f(1)
		case "false":
			return f(0)
		default:
			return f(sf4(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return f(1)
		case "false":
			return f(0)
		default:
			return f(zf4(a))
		}
	}
	return 0
}

// I comma sep bytes
func Iscz(i []int) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, Is(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func Iscs(i []int) (out s) {
	return s(Iscz(i))
}
func csI(a s) (i []int) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sI(v))
	}
	return i
}
func ddscz(i []int8) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, dds(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func ddscs(i []int8) (out s) {
	return s(ddscz(i))
}
func csdds(a s) (i []int8) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sdd(v))
	}
	return i
}
func d2scz(i []int16) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, d2s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func d2scs(i []int16) (out s) {
	return s(d2scz(i))
}
func csd2s(a s) (i []int16) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sd2(v))
	}
	return i
}
func d4scz(i []int32) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, d4s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func d4scs(i []int32) (out s) {
	return s(d4scz(i))
}
func csd4s(a s) (i []int32) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sd4(v))
	}
	return i
}
func dscz(i []int64) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, ds(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func dscs(i []int64) (out s) {
	return s(dscz(i))
}
func csds(a s) (i []int64) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sd(v))
	}
	return i
}
func Uscz(i []uint) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, Us(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func Uscs(i []uint) (out s) {
	return s(Uscz(i))
}
func csUs(a s) (i []uint) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sU(v))
	}
	return i
}

// bytes to comma seporate bytes
func uuscz(i []uint8) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, uus(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func uuscs(i []uint8) (out s) {
	return s(uuscz(i))
}

// comma seporate byte value string to bytes
func csuus(a s) (i []uint8) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, suu(v))
	}
	return i
}

// uint16s to comman seporate bytes
func u2scz(i []uint16) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, u2s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func u2scs(i []uint16) (out s) {
	return s(u2scz(i))
}

// comma seporate uint16 string to uint16s
func csu2s(a s) (i []uint16) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, su2(v))
	}
	return i
}

// uint32s to comma seporate bytes
func u4scz(i []uint32) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, u4s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func u4scs(i []uint32) (out s) {
	return s(u4scz(i))
}

// comma seporate uint32 string to uint32s
func csu4s(a s) (i []uint32) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, su4(v))
	}
	return i
}

// uint64s to comma seporate uint64s string
func uscz(i []uint64) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, us(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func uscs(i []uint64) (out s) {
	return s(uscz(i))
}

// comma seporate uint64 string to uint64s
func csus(a s) (i []uint64) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, su(v))
	}
	return i

}

// float32s to comma seporate float32s string
func f4scz(i []float32) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, f4s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func f4scs(i []float32) (out s) {
	return s(f4scz(i))
}

// comma seporate float32s string to float32
func csf4s(a s) (i []float32) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sf4(v))
	}
	return i
}

// float64s to comma seporate float64s string
func fscz(i []float64) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, Fs(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func fscs(i []float64) (out s) {
	return s(fscz(i))
}

// comma seporate float64s string to float64s
func csfs(a s) (i []float64) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sf(v))
	}
	return i
}
func boscz(i []bool) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, bos(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func boscs(i []bool) (out s) {
	return s(boscz(i))
}
func csbos(a s) (i []bool) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sbo(v))
	}
	return i
}
func sscz(i []s) (out z) {
	b := z{}
	for n, v := range i {
		b = append(b, s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func sscs(i []string) (out s) {
	return s(sscz(i))
}
func csss(a s) (i []string) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, v)
	}
	return i
}

func tystr(t any) string {
	switch a := t.(type) {
	case int:
		return Is(a) + "i8"
	case int8:
		return dds(a) + "i1"
	case int16:
		return d2s(a) + "i2"
	case int32:
		return d4s(a) + "i4"
	case int64:
		return ds(a) + "i8"
	case uint:
		return Us(a) + "u8"
	case uint8:
		return uus(a) + "u1"
	case uint16:
		return u2s(a) + "u2"
	case uint32:
		return u4s(a) + "u4"
	case uint64:
		return us(a) + "u8"
	case float32:
		return us(a) + "f4"
	case float64:
		return us(a) + "f8"
	case bool:
		return bos(a)
	case string:
		return "\"" + senq(a) + "\""
	case []int:
		return "i8s[" + Iscs(a) + "]"
	case []int8:
		return "i1s[" + ddscs(a) + "]"
	case []int16:
		return "i2s[" + d2scs(a) + "]"
	case []int32:
		return "i4s[" + d4scs(a) + "]"
	case []int64:
		return "i8s[" + dscs(a) + "]"
	case []uint:
		return "us[" + Uscs(a) + "]"
	case []uint8:
		return "u1s[" + uuscs(a) + "]"
	case []uint16:
		return "u2s[" + u2scs(a) + "]"
	case []uint32:
		return "u4s[" + u4scs(a) + "]"
	case []uint64:
		return "u8s[" + uscs(a) + "]"
	case []float32:
		return "f4s[" + f4scs(a) + "]"
	case []float64:
		return "u8s[" + fscs(a) + "]"
	case []bool:
		return "bos[" + boscs(a) + "]"
	case []string:
		return "strs[" + sscs(a) + "]"
	default:
		ppr("未知数据类型", tn(a))
	}
	return ""
}
func strty(a string) any {
	ty := z{}
	i := 0
	if isd(a[0]) {
		for ; i < len(a); i += 1 {
			if isd(a[i]) {
				continue
			}
			ty = append(ty, a[i])
		}
	} else {
		for ; i < len(a); i += 1 {
			if isad(a[i]) {
				ty = append(ty, a[i])
			}
			break
		}
	}
	switch s(ty) {
	case "i1":
		return sdd(a[:i])
	case "i2":
		return sd2(a[:i])
	case "i4":
		return sd4(a[:i])
	case "i8":
		return sd(a[:i])
	case "u1":
		return suu(a[:i])
	case "u2":
		return su2(a[:i])
	case "u4":
		return su4(a[:i])
	case "u8":
		return su(a[:i])
	case "f4":
		return su(a[:i])
	case "f8":
		return su(a[:i])
	case "bo":
		return sbo(a[:i])
	case "str":
		return a[1 : len(a)-1]
	case "i1s":
		return csdds(a[i+1 : len(a)-1])
	case "i2s":
		return csd2s(a[i+1 : len(a)-1])
	case "i4s":
		return csd4s(a[i+1 : len(a)-1])
	case "i8s":
		return csds(a[i+1 : len(a)-1])
	case "u1s":
		return csuus(a[i+1 : len(a)-1])
	case "u2s":
		return csu2s(a[i+1 : len(a)-1])
	case "u4s":
		return csu4s(a[i+1 : len(a)-1])
	case "u8s":
		return csus(a[i+1 : len(a)-1])
	case "f4s":
		return csf4s(a[i+1 : len(a)-1])
	case "f8s":
		return csfs(a[i+1 : len(a)-1])
	case "bos":
		return csbos(a[i+1 : len(a)-1])
	case "strs":
		return csss(a[i+1 : len(a)-1])
	default:
		ppr("未知数据类型", a)
	}
	return nil
}

func preword(v s) s {
	v = strl(v, " \r\n\t")
	out := []rune{}
	for _, c := range v {
		if isecd(c) {
			out = append(out, c)
		}
		break
	}
	return s(out)
}

// string previous unicode char 128;
func spc128(v s) s {
	v = strs(v)
	v = sr(v, "\n", "\\n")
	v = sr(v, "\t", "\\t")
	vrune := []rune(v)
	if len(vrune) >= 128 {
		return s(vrune[:128])
	} else {
		return v
	}
}

// ListZipFiles 读取 zip 并返回内部文件列表
func ListZipFiles(zipPath string) ([]string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	var files []string
	for _, f := range r.File {
		// 只列出文件，跳过目录
		if !f.FileInfo().IsDir() {
			files = append(files, f.Name)
		}
	}
	return files, nil
}

// GetFileContentType 获取本地文件的 Content-Type
func GetFileContentType(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// 只需要读取前 512 字节即可判断类型
	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil {
		return "", err
	}

	// 系统自带的 MIME 类型检测
	ctype := http.DetectContentType(buf[:n])
	return ctype, nil
}

type DirElement interface {
	TypeName() string
	Name() string
	SetValue(val any) (er error)
	GetValue() (val any, er error)
	Size() int64
	Path() string
	Root() DirElement
	Parent() DirElement
}

var BlockDbHeadMark string = "wlbblockdb"

type BlockDb struct {
	path        string
	df          *os.File
	dbmaxsize   int64
	Blocksize   int64
	Endpos      int64
	Headsize    int64
	Curid       int64 //当前最大ID值;
	FreeCurAddr int64 //释放的块记录栈当前块地址;
	FreeBufPos  int64 //释放的块记录栈元素当前位置;
	AttrBits    int64 //头部属性bits,2bits:00时-结尾块,01时-有下一块地址,没有块数量,10时-有下一块地址,还cntbits 2bytes,11时-有下一块地址,还cntbits 4bytes;
	//计算出来的
	BlockDbsizeBits int64
	Headinnerend    int64 //内部头块结束位置, 后边可以加自定义内容, 加多少头快大小确定;
	AddrBits        int64 //地址占用bits;
	TwoAddrBtn      int64 //元素栈头部:AddrBits前一块地址+AddrBits下一块地址, 释放的块当前块地址FreeCurAddr;
	AttrAddrBits    int64 //链块头部:AttrBits(1bit是否有下一块+1bit是否有块数量)+38bit地址左移bocksize位数
	BlockDbCntBits  int64
	AttrAddrBknBtn  int64 //属性加地址加块数量

	freepool *BlockDbFixSizePool
	diraddr  int64
}

// blocksize规定数据库大小,文件数据库会提取分配,硬盘分区不会;
func OpenBlockDb(dbfilepath string, dbmaxsize, blocksize int64, head []byte) *BlockDb {
	b := &BlockDb{path: dbfilepath}
	if blocksize%512 != 0 {
		panic("block size error")
	}
	if dbmaxsize%blocksize != 0 {
		panic("dbmaxsize size error")
	}
	var maxsize int64
	if blocksize == 512 {
		maxsize = d(1 << 47)
	} else if blocksize == 4096 {
		maxsize = d(1 << 55)
	} else {
		ppr("blocksize==", blocksize, "设计上没有支持")
	}
	wpr("打开BlockDb数据库", dbfilepath, maxsize, blocksize)
	if strings.LastIndexAny(dbfilepath, "\\/") != -1 {
		e := os.MkdirAll(dbfilepath[:strings.LastIndexAny(dbfilepath, "\\/")], 0666)
		if e != nil {
			dpr(e)
		}
	}
	b.dbmaxsize = dbmaxsize
	b.Blocksize = blocksize
	if blocksize >= led(head) {
		b.Endpos = blocksize * 2
		b.Headsize = blocksize * 2
	} else {
		b.Endpos = led(head) * 2
		b.Headsize = led(head) * 2
	}
	b.Curid = 0
	b.AttrBits = 1
	b.BlockDbCntBits = 16
	_, pse := os.Stat(dbfilepath)
	var dfe error
	b.df, dfe = os.OpenFile(dbfilepath, os.O_CREATE|os.O_RDWR, 0666)
	if dfe != nil {
		dpr(dfe)
		return nil
	}
	if runtime.GOOS == "windows" && si(dbfilepath, "\\\\.\\") == -1 || runtime.GOOS != "windows" && si(dbfilepath, "/dev/") == -1 {
		ed, ede := b.df.Seek(0, os.SEEK_END)
		if ede != nil {
			wpr("block open error", ede)
			return nil
		}
		if ed < dbmaxsize {
			b.df.Truncate(dbmaxsize)
			b.df.Sync()
		}
	}
	if pse != nil {
		b.WriteHead(head)
	} else {
		b.ReadHead(head)
	}
	b.BlockDbsizeBits = nbin[int64](b.Blocksize - 1)
	b.AddrBits = nbin[int64](maxsize-1) - b.BlockDbsizeBits
	b.AttrAddrBits = b.AttrBits + b.AddrBits                               //链块头部:AttrBits(1bit是否有下一块+1bit是否有块数量)+38bit地址左移bocksize位数+[32bits连续块数量]+数据
	b.AttrAddrBknBtn = dDivCeil(b.AttrBits+b.AddrBits+b.BlockDbCntBits, 8) //
	b.TwoAddrBtn = dDivCeil(b.AddrBits*2, 8)                               //用于前后移动的数据块,例如数据池;
	//参数完毕,初始化对象
	b.freepool = b.NewFixSizePool(dDivCeil(b.AddrBits+1, 8), b.FreeCurAddr, b.FreeBufPos)
	return b
}

func (b *BlockDb) NewId() (nid int64) {
	return atomic.AddInt64(&b.Curid, 1)
}

// head bufferz中无自定义数据可以为nil;
func (b *BlockDb) Sync(hb []byte) (er error) {
	b.freepool.Sync()
	er = b.WriteHead(hb)
	return er
}

// =Sync;head block after 109 bytes is user self space; last 20 bytes is sha1;hb size align sector;
func (b *BlockDb) WriteHead(hb []byte) error {
	if led(hb)%b.Blocksize != 0 {
		panic("block size error")
	}
	if hb == nil {
		hb = make([]byte, b.Blocksize)
	}
	b.df.Sync()
	if b.Endpos == 0 {
		b.Endpos = 2 * led(hb)
	}
	if b.freepool != nil {
		b.FreeCurAddr = b.freepool.addr
		b.FreeBufPos = b.freepool.blockbufpos
	}
	if len(BlockDbHeadMark) > 10 {
		BlockDbHeadMark = BlockDbHeadMark[:10]
	}
	copy(hb, BlockDbHeadMark)
	b.Headinnerend = 10
	zsn[int64](hb, 10*8, 18*8, b.dbmaxsize)
	b.Headinnerend += 8
	zsn[int64](hb, 18*8, 26*8, b.Blocksize)
	b.Headinnerend += 8
	zsn[int64](hb, 26*8, 34*8, b.Endpos)
	b.Headinnerend += 8
	zsn[int64](hb, 34*8, 42*8, b.Headsize)
	b.Headinnerend += 8
	zsn[int64](hb, 42*8, 50*8, b.Curid)
	b.Headinnerend += 8
	zsn[int64](hb, 50*8, 58*8, b.FreeCurAddr)
	b.Headinnerend += 8
	zsn[int64](hb, 58*8, 66*8, b.FreeBufPos)
	b.Headinnerend += 8
	zsn[int64](hb, 66*8, 74*8, b.AttrBits)
	b.Headinnerend += 8

	a1 := sha1.New()
	a1.Write(hb[:len(hb)-20])
	copy(hb[len(hb)-20:], a1.Sum(nil))
	b.df.Seek(d(len(hb)), os.SEEK_SET)
	b.df.Write(hb)
	b.df.Sync()
	b.df.Seek(0, os.SEEK_SET)
	b.df.Write(hb)
	b.df.Sync()
	return nil
}

func (b *BlockDb) ReadHead(hb []byte) error {
	if led(hb)%b.Blocksize != 0 {
		panic("block size error")
	}
	if hb == nil {
		hb = make([]byte, b.Blocksize)
	}
	hb1 := make([]byte, b.Blocksize)
	b.df.ReadAt(hb, 0)
	b.df.ReadAt(hb1, led(hb))
	a := sha1.New()
	a.Write(hb[:len(hb)-20])
	a1 := sha1.New()
	a1.Write(hb1[:len(hb1)-20])
	s0 := a.Sum(nil)
	s1 := a1.Sum(nil)
	b0 := bytes.Compare(hb[len(hb)-20:], s0) == 0
	b1 := bytes.Compare(hb1[len(hb1)-20:], s1) == 0
	if b0 == true && b1 == true || b0 == true && b1 == false || b0 == false && b1 == true {
		wfirst := false
		if b0 == true && b1 == true && bytes.Compare(s0, s1) != 0 {
			copy(hb, hb1)
			wfirst = true
		} else if b0 == false && b1 == true {
			copy(hb, hb1)
			wfirst = true
		}
		b.Headinnerend = 10
		b.dbmaxsize = zgn[int64](hb, 10*8, 18*8)
		b.Headinnerend += 8
		b.Blocksize = zgn[int64](hb, 18*8, 26*8)
		b.Headinnerend += 8
		b.Endpos = zgn[int64](hb, 26*8, 34*8)
		b.Headinnerend += 8
		b.Headsize = zgn[int64](hb, 34*8, 42*8)
		b.Headinnerend += 8
		b.Curid = zgn[int64](hb, 42*8, 50*8)
		b.Headinnerend += 8
		b.FreeCurAddr = zgn[int64](hb, 50*8, 58*8)
		b.Headinnerend += 8
		b.FreeBufPos = zgn[int64](hb, 58*8, 66*8)
		b.Headinnerend += 8
		b.AttrBits = zgn[int64](hb, 66*8, 74*8)
		b.Headinnerend += 8

		if wfirst {
			b.df.WriteAt(hb, 0)
			b.df.Sync()
		}
		return nil
	} else {
		ppr("数据库开失败")
		return e("block data eror")
	}
}

func (b *BlockDb) NewBlockDbAddr(size int64) (addr int64, er error) {
	if size%b.Blocksize != 0 {
		size += b.Blocksize - size%b.Blocksize
		ppr("new space mod blocksize none zero error.")
	}
	if b.Endpos+size <= b.dbmaxsize {
		addr = b.Endpos
		b.Endpos += size
		return addr, nil
	} else {
		if runtime.GOOS == "windows" && si(b.path, "\\\\.\\") == -1 || runtime.GOOS != "windows" && si(b.path, "/dev/") == -1 {
			olddbsize := b.dbmaxsize
			er := b.df.Truncate(olddbsize + size)
			if er != nil {
				return 0, er
			}
			b.dbmaxsize += size
			er = b.df.Sync()
			if er != nil {
				return 0, er
			}
			return olddbsize, nil
		}
		return 0, e("分配空间超出数据库大小错误")
	}
}

func (b *BlockDb) Close(hb []byte) (er error) {
	if b.df != nil {
		er = b.Sync(hb)
		if er != nil {
			return er
		}
		er = b.df.Close()
		b.df = nil
		return er
	}
	return nil
}

// 返回nil失败; 链块头部:1bit是否有下一块+1bit是否有块数量+38bit地址左移bocksize位数+[32bit连续块数量]+数据
func (b *BlockDb) Alloc(size int64) (addrs []int64, er error) {
	if size == 0 {
		size = b.Blocksize //也许是要个固定地址
		return nil, e("algorithm error")
	}
	remainsize := size
	for {
		fad := b.freepool.Get()
		if len(fad) == 0 {
			break
		}
		addr := zgn[int64](fad, 0, led(fad)*8)
		if addr&(1<<b.AddrBits) != 0 { //是两个数值的范围存储空间;
			addr &^= 1 << b.AddrBits //范围尾端地址
			fad1 := b.freepool.Get()
			addrb := zgn[int64](fad1, 0, led(fad1)*8) //范围开始地址
			if addrb&(1<<b.AddrBits) != 0 {
				return nil, e("Alloc 释放空间栈记录开始值大于结束值错误:", "begin", addrb, "end", addr)
			}
			if addrb == 0 {
				ppr("Alloc 不可能出现的开始未知错误", "size", size, "addrbegin", addrb, "addrend", addr)
			}
			if b.AttrAddrBknBtn+remainsize <= b.Blocksize {
				addrs = append(addrs, addr-b.Blocksize)
				freeblocksize := (addr - addrb) - b.Blocksize
				if freeblocksize == b.Blocksize {
					b.freepool.Put(dz(addrb)[8-dDivCeil(1+b.AddrBits, 8):])
				} else {
					b.freepool.Put(dz(addrb)[8-dDivCeil(1+b.AddrBits, 8):])                                       //Put开始地址
					b.freepool.Put(dz((addrb + freeblocksize) | (1 << b.AddrBits))[8-dDivCeil(1+b.AddrBits, 8):]) //put结束地址
				}
				return addrs, nil
			} else if remainsize+b.AttrAddrBknBtn <= addr-addrb {
				remainblocksize := b.AttrAddrBknBtn + remainsize + modmiss[int64](b.AttrAddrBknBtn+remainsize, b.Blocksize)
				addrs = append(addrs, (addr-remainblocksize)|(1<<b.AddrBits))
				addrs = append(addrs, addr)
				freeblocksize := (addr - addrb) - remainblocksize
				if freeblocksize == b.Blocksize {
					b.freepool.Put(dz(addrb)[8-dDivCeil(1+b.AddrBits, 8):])
				} else {
					b.freepool.Put(dz(addrb)[8-dDivCeil(1+b.AddrBits, 8):])
					b.freepool.Put(dz((addrb + freeblocksize) | (1 << b.AddrBits))[8-dDivCeil(1+b.AddrBits, 8):])
				}
				return addrs, nil
			} else { //地址空间不够
				for st := addrb; st < addr; st += ((1 << (b.BlockDbCntBits)) - 1) * b.Blocksize { //块数量能表示的最大中间块大小
					if st+((1<<(b.BlockDbCntBits))-1)*b.Blocksize < addr {
						addrs = append(addrs, st|(1<<b.AddrBits))
						addrs = append(addrs, st+((1<<(b.BlockDbCntBits))-1)*b.Blocksize)
						remainsize -= ((1<<(b.BlockDbCntBits))-1)*b.Blocksize - b.AttrAddrBknBtn
					} else {
						if addr-st == b.Blocksize {
							addrs = append(addrs, st)
							remainsize -= b.Blocksize - b.AttrAddrBknBtn
						} else {
							addrs = append(addrs, st|(1<<b.AddrBits))
							addrs = append(addrs, addr)
							remainsize -= addr - st - b.AttrAddrBknBtn
						}
					}
				}
			}
		} else { //1个blocksize
			addrs = append(addrs, addr)
			if b.Blocksize-b.AttrAddrBknBtn >= remainsize {
				return addrs, nil
			} else {
				remainsize -= b.Blocksize - b.AttrAddrBknBtn
			}
		}
	}
	if b.AttrAddrBknBtn+remainsize <= b.Blocksize {
		addr, er := b.NewBlockDbAddr(b.Blocksize)
		if er != nil {
			return nil, er
		}
		if addr > 0 {
			addrs = append(addrs, addr)
			return addrs, nil
		} else {
			return nil, e("分配空间失败,没有可用空间用于分配错误.")
		}
	} else { //有append不能有最大大小:if b.AttrAddrBknBtn+remainsize <= 1<<(b.AttrAddrBknBtn*8) { //小于最后一块能表示的最大大小
		for b.AttrAddrBknBtn+remainsize > (1<<(b.BlockDbCntBits))*b.Blocksize {
			addr, er := b.NewBlockDbAddr((1 << (b.BlockDbCntBits)) * b.Blocksize)
			if er != nil {
				return nil, er
			}
			if addr > 0 {
				addrs = append(addrs, addr|(1<<b.AddrBits))
				addrs = append(addrs, addr+(1<<(b.BlockDbCntBits))*b.Blocksize)
				remainsize -= (1<<(b.BlockDbCntBits))*b.Blocksize - b.AttrAddrBknBtn
			} else {
				return nil, e("分配空间失败,没有可用空间用于分配错误.")
			}
		}
		if remainsize > 0 {
			remainblocksize := b.AttrAddrBknBtn + remainsize + modmiss[int64](b.AttrAddrBknBtn+remainsize, b.Blocksize)
			addr, er := b.NewBlockDbAddr(remainblocksize)
			if er != nil {
				return nil, er
			}
			if addr > 0 {
				addrs = append(addrs, addr|(1<<b.AddrBits))
				addrs = append(addrs, addr+remainblocksize)
				return addrs, nil
			} else {
				return nil, e("分配空间失败,没有可用空间用于分配错误.")
			}
		} else {
			return addrs, nil
		}
	}
}

func (b *BlockDb) Free(addrb, addre int64) (er error) {
	if addre < addrb {
		ppr("结尾地址大于开始地址错误")
	}
	if addrb == 0 {
		ppr("address value is 0 error")
	}
	if addrb-addre == 0 {
		return nil
	}
	if addrb%b.Blocksize != 0 && addre%b.Blocksize != 0 {
		ppr("地址没有块对齐", "addr begin", addrb, "addr end", addre, "addre%b.Blocksize", addre%b.Blocksize)
		return e("地址没有块对齐", "addr begin", addrb, "addr end", addre, "addre%b.Blocksize", addre%b.Blocksize)
	}
	if addre-addrb == b.Blocksize {
		// if addrb >= 1<<b.AddrBits {
		// 	ppr("address value error")
		// }
		er = b.freepool.Put(dz(addrb)[8-dDivCeil(b.AddrBits+1, 8):])
	} else {
		addrb &^= 1 << b.AddrBits //释放地址段开始位置清理标记
		b.freepool.Put(dz(addrb)[8-dDivCeil(b.AddrBits+1, 8):])
		er = b.freepool.Put(dz(addre | (1 << b.AddrBits))[8-dDivCeil(b.AddrBits+1, 8):])
	}
	return er
}

func (b *BlockDb) FreeAll(addrs []int64) (er error) {
	sort.Slice(addrs, func(i, j int) bool {
		return addrs[i]&^(1<<b.AddrBits) < addrs[j]&^(1<<b.AddrBits)
	})
	for i := 0; i < len(addrs); i += 1 {
		if addrs[i]&(1<<b.AddrBits) != 0 {
			beg := addrs[i] &^ (1 << b.AddrBits)
			end := addrs[i+1]
			i += 1
			for i+1 < len(addrs) && end == addrs[i+1]&^(1<<b.AddrBits) {
				if addrs[i+1]&(1<<b.AddrBits) != 0 {
					end = addrs[i+2]
					i += 2
				} else {
					end = addrs[i+1] + b.Blocksize
					i += 1
				}
			}
			er = b.Free(beg, end)
		} else {
			beg := addrs[i]
			end := addrs[i] + b.Blocksize
			for i+1 < len(addrs) && end == addrs[i+1]&^(1<<b.AddrBits) {
				if addrs[i+1]&(1<<b.AddrBits) != 0 {
					end = addrs[i+2]
					i += 2
				} else {
					end = addrs[i+1] + b.Blocksize
					i += 1
				}
			}
			er = b.Free(beg, end)
		}
		if er != nil {
			return er
		}
	}
	return nil
}

func (b *BlockDb) PeekAddr() (addr int64) {
	fad := b.freepool.Get()
	if len(fad) == 0 {
		return b.Endpos
	}
	addr = zgn[int64](fad, 0, led(fad)*8)
	if addr&(1<<b.AddrBits) != 0 {
		addr &^= 1 << b.AddrBits
		return addr
	} else {
		return addr
	}
}

// 返回0失败;地址:2bit attr+addr bits+16 bits block count;
func (b *BlockDb) WriteAll(data []byte) (newaddr int64, er error) {
	addrs, er := b.Alloc(led(data))
	if er != nil {
		return 0, er
	}
	blockbuf := make([]byte, b.Blocksize)
	dcur := d0
	for i := 0; i < len(addrs); i += 1 {
		addr := addrs[i]
		if addr&(1<<b.AddrBits) != 0 {
			blockcnt := (addrs[i+1] - (addr &^ (1 << b.AddrBits))) / b.Blocksize
			if i+1 == len(addrs)-1 { //最后1块记录这块大小块数量;
				zsn[int64](blockbuf, 0, b.AttrBits, 0)                                  //0 表示最后一块, 1 表示有下一块;
				zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, led(data)-dcur) //有下一块时, 这里是地址, 最后一块这里是最后一块数据大小;
				zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, blockcnt-1)    //块的数量最后块填0表示无效;
				copy(blockbuf[b.AttrAddrBknBtn:], data[dcur:dcur+b.Blocksize-b.AttrAddrBknBtn])
				b.df.WriteAt(blockbuf, addrs[i]&^(1<<b.AddrBits))
				dcur += b.Blocksize - b.AttrAddrBknBtn
				b.df.WriteAt(data[dcur:], addrs[i]&^(1<<b.AddrBits)+b.Blocksize) //没按照块写
				return addrs[0] &^ (1 << b.AddrBits), nil
			} else {
				zsn[int64](blockbuf, 0, b.AttrBits, 1)
				zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrs[i+2]&^(1<<b.AddrBits))
				if blockcnt > 1<<(b.BlockDbCntBits) {
					ppr("中间块数量分配错误", blockcnt)
				}
				zsn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8, blockcnt-1) //块数量存时-1
				copy(blockbuf[b.AttrAddrBknBtn:], data[dcur:dcur+b.Blocksize-b.AttrAddrBknBtn])
				b.df.WriteAt(blockbuf, addrs[i]&^(1<<b.Blocksize))
				dcur += b.Blocksize - b.AttrAddrBknBtn
				b.df.WriteAt(data[dcur:dcur+(blockcnt-1)*b.Blocksize], addrs[i]&^(1<<b.Blocksize)+b.Blocksize)
				dcur += (blockcnt - 1) * b.Blocksize
			}
		} else { //单块blocksize
			if i == len(addrs)-1 {
				zsn[int64](blockbuf, 0, b.AttrBits, 0) //没下一块
				zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, led(data)-dcur)
				zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, 0) //0就是1块
				copy(blockbuf[b.AttrAddrBknBtn:], data[dcur:])
				b.df.WriteAt(blockbuf, addrs[i])
				return addrs[0] &^ (1 << b.AddrBits), nil
			} else {
				zsn[int64](blockbuf, 0, b.AttrBits, 1) //有下一块
				zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrs[i+1])
				zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, 0) //0就是1块
				copy(blockbuf[b.AttrAddrBknBtn:], data[dcur:dcur+b.Blocksize-b.AttrAddrBknBtn])
				b.df.WriteAt(blockbuf, addrs[i])
				dcur += b.Blocksize - b.AttrAddrBknBtn
			}
		}
	}
	return 0, e("不可能的运行位置", "data len", len(data), "dcur", dcur)
}

func (b *BlockDb) ReadAll(inaddr int64, inbuf []byte) (out []byte, er error) {
	if inaddr <= 0 {
		return nil, e("数据地址不可能小于等于0")
	}
	if inbuf != nil {
		inbuf = inbuf[:0]
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	for {
		_, rder := b.df.ReadAt(blockbuf, addr)
		if rder != nil {
			return nil, rder
		}
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b1 //0最后块,1表示有下一块
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
		blockcnt := zgn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8) + 1 //块数量去除时加1
		switch attr {
		case 0:
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				inbuf = append(inbuf, blockbuf[b.AttrAddrBknBtn:b.AttrAddrBknBtn+addr_or_size]...)
				return inbuf, nil
			} else {
				inbuf = append(inbuf, blockbuf[b.AttrAddrBknBtn:]...)
				addrcur := addr + b.Blocksize
				rdbuf := make([]byte, 256*1024)
				for ad := b.Blocksize - b.AttrAddrBknBtn; ad < addr_or_size; ad += 256 * 1024 {
					rdlen := d(256 * 1024)
					if addr_or_size-ad < 256*1024 {
						rdlen = addr_or_size - ad
					}
					b.df.ReadAt(rdbuf[:rdlen], addrcur)
					inbuf = append(inbuf, rdbuf[:rdlen]...)
					addrcur += rdlen
				}
				return inbuf, nil
			}
		case 1:
			inbuf = append(inbuf, blockbuf[b.AttrAddrBknBtn:]...)
			addrcur := addr + b.Blocksize
			rdbuf := make([]byte, 256*1024)
			for ad := b.Blocksize; ad < blockcnt*b.Blocksize; ad += 256 * 1024 {
				rdlen := d(256 * 1024)
				if blockcnt*b.Blocksize-ad < 256*1024 {
					rdlen = blockcnt*b.Blocksize - ad
				}
				b.df.ReadAt(rdbuf[:rdlen], addrcur)
				inbuf = append(inbuf, rdbuf[:rdlen]...)
				addrcur += rdlen
			}
			addr = addr_or_size
		default:
			return nil, e("错误属性标记")
		}
	}
	return nil, e("不可能运行到的位置", inaddr, len(inbuf))
}

func (b *BlockDb) Append(inaddr int64, appenddata []byte) (er error) {
	if inaddr <= 0 {
		return e("数据地址不可能小于等于0")
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	for {
		b.df.ReadAt(blockbuf, addr)
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b1                               //0 最后块,1 有下一块
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)         //最后块这里是最后块数据大小,否则是下一块地址
		blockcnt := zgn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8) + 1 //块数量去除时加1
		switch attr {
		case 0:
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				if led(appenddata)+addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
					copy(blockbuf[b.AttrAddrBknBtn+addr_or_size:], appenddata)
					zsn[int64](blockbuf, 0, b.AttrBits, 0)
					zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addr_or_size+led(appenddata))
					zsn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8, 0) //块数量存时-1
					_, er = b.df.WriteAt(blockbuf, addr)
					return er
				} else {
					copy(blockbuf[b.AttrAddrBknBtn+addr_or_size:], appenddata[:b.Blocksize-b.AttrAddrBknBtn-addr_or_size])
					addrwrite, er := b.WriteAll(appenddata[b.Blocksize-b.AttrAddrBknBtn-addr_or_size:])
					if er != nil {
						return er
					}
					zsn[int64](blockbuf, 0, b.AttrBits, 1)
					zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrwrite)
					zsn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8, 0) //块数量存时-1
					_, er = b.df.WriteAt(blockbuf, addr)
					return er
				}
			} else {
				if led(appenddata)+addr_or_size <= blockcnt*b.Blocksize-b.AttrAddrBknBtn {
					lastblockaddr := addr + blockcnt*b.Blocksize - b.Blocksize
					blockbuf1 := make([]byte, b.Blocksize)
					b.df.ReadAt(blockbuf1, lastblockaddr)
					lastblocksize := (b.AttrAddrBknBtn + addr_or_size) % b.Blocksize
					copy(blockbuf1[lastblocksize:], appenddata)
					b.df.WriteAt(blockbuf1, lastblockaddr)
					zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addr_or_size+led(appenddata))
					_, er = b.df.WriteAt(blockbuf, addr)
					return er
				} else {
					lastblockaddr := addr + blockcnt*b.Blocksize - b.Blocksize
					blockbuf1 := make([]byte, b.Blocksize)
					b.df.ReadAt(blockbuf1, lastblockaddr)
					lastblocksize := (b.AttrAddrBknBtn + addr_or_size) % b.Blocksize
					copy(blockbuf1[lastblocksize:], appenddata[:b.Blocksize-lastblocksize])
					b.df.WriteAt(blockbuf1, lastblockaddr)
					addrwrote, er := b.WriteAll(appenddata[b.Blocksize-lastblocksize:])
					if er != nil {
						return er
					}
					zsn[int64](blockbuf, 0, b.AttrBits, 1)
					zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrwrote)
					_, er = b.df.WriteAt(blockbuf, addr)
					return er
				}
			}
		case 1:
			addr = addr_or_size
		default:
			return e("位置属性值")
		}
	}
	return e("不可能运行到的位置", inaddr, len(appenddata))
}

func (b *BlockDb) WriteAt(inaddr, pos int64, data []byte, truncate bool) (er error) {
	//这种方式不是安全的写,中途断电可能数据错误
	if inaddr <= 0 {
		return e("数据地址不可能小于等于0")
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	curpos := d0
	pdata := data
	freeaddr1 := func(addr1 int64) bool {
		addrs := []int64{}
		for {
			b.df.ReadAt(blockbuf, addr1)
			attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b11
			addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
			blockcnt := zgn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8) + 1
			switch attr {
			case 0:
				if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
					addrs = append(addrs, dabs(addr1))
					b.FreeAll(addrs)
					return true
				} else {
					addrs = append(addrs, dabs(addr1)|(1<<b.AddrBits))
					addrs = append(addrs, dabs(addr1)+blockcnt*b.Blocksize)
					b.FreeAll(addrs)
					return true
				}
			case 1:
				addrs = append(addrs, dabs(addr1)|(1<<b.AddrBits))
				addrs = append(addrs, dabs(addr1)+blockcnt*b.Blocksize)
				addr1 = addr_or_size
			default:
				ppr("未知属性值")
			}
		}
		return false
	}
	for {
		b.df.ReadAt(blockbuf, addr)
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b11
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
		blockcnt := zgn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8) + 1
		switch attr {
		case 0: //表示最后一块;
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				if pos <= curpos+b.Blocksize-b.AttrAddrBknBtn {
					back := curpos + b.Blocksize - b.AttrAddrBknBtn - pos
					if led(pdata) <= back {
						bufst := b.Blocksize - back
						copy(blockbuf[bufst:], pdata)
						zsn[int64](blockbuf, 0, b.AttrBits, 0)
						lsize := bufst - b.AttrAddrBknBtn + led(pdata)
						zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, lsize)
						zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, 0)
						b.df.WriteAt(blockbuf, addr)
						return nil
					} else {
						start := b.Blocksize - back
						copy(blockbuf[start:], pdata[:back])
						pdata = pdata[back:]
						addrwrite, er := b.WriteAll(pdata)
						if er != nil {
							return er
						}
						zsn[int64](blockbuf, 0, b.AttrBits, 1)
						zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrwrite)
						zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, 0)
						_, er = b.df.WriteAt(blockbuf, addr)
						return er
					}
				} else {
					return b.Append(inaddr, append(make([]byte, pos-(curpos+addr_or_size)), pdata...))
				}
			} else {
				if pos <= curpos+blockcnt*b.Blocksize-b.AttrAddrBknBtn {
					back := curpos + blockcnt*b.Blocksize - b.AttrAddrBknBtn - pos
					if led(pdata) <= back {
						staddr := addr + blockcnt*b.Blocksize - back
						edaddr := staddr + led(pdata)
						datasize := (blockcnt*b.Blocksize - b.AttrAddrBknBtn - back) + led(pdata)
						if staddr%b.Blocksize != 0 {
							bufed := staddr % b.Blocksize
							staddr = staddr - staddr%b.Blocksize
							if staddr == addr {
								cped := led(blockbuf[bufed:])
								if led(pdata) < cped {
									cped = led(pdata)
								}
								copy(blockbuf[bufed:], pdata[:cped])
								pdata = pdata[cped:]
							} else {
								blockbuf1 := make([]byte, b.Blocksize)
								b.df.ReadAt(blockbuf1, staddr)
								cped := led(blockbuf1[bufed:])
								if led(pdata) < cped {
									cped = led(pdata)
								}
								copy(blockbuf1[bufed:], pdata[:cped])
								pdata = pdata[cped:]
								b.df.WriteAt(blockbuf1, staddr)
							}
							staddr += b.Blocksize
						}
						if edaddr%b.Blocksize != 0 {
							bufed := edaddr % b.Blocksize
							edaddr = edaddr - edaddr%b.Blocksize
							blockbuf1 := make([]byte, b.Blocksize)
							b.df.ReadAt(blockbuf1, edaddr)
							cpst := led(pdata) - bufed
							if cpst >= 0 { //开始结束在同一块中会负数无效
								if cpst > led(pdata) {
									cpst = led(pdata)
								}
								copy(blockbuf1[:bufed], pdata[cpst:])
								if cpst < led(pdata) {
									b.df.WriteAt(blockbuf1, edaddr)
								}
							}
						}
						if edaddr-staddr > 0 && edaddr-staddr <= led(pdata) {
							b.df.WriteAt(pdata[:edaddr-staddr], staddr)
						}
						if truncate {
							zsn[int64](blockbuf, 0, b.AttrBits, 0)
							zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, datasize)
							nowblockcnt := dDivCeil(b.AttrAddrBknBtn+datasize, b.Blocksize)
							if blockcnt-nowblockcnt == 1 {
								b.FreeAll([]int64{addr + blockcnt*b.Blocksize - b.Blocksize})
							} else if blockcnt-nowblockcnt > 1 {
								b.FreeAll([]int64{(addr + blockcnt*b.Blocksize - (blockcnt-nowblockcnt)*b.Blocksize) | (1 << b.AddrBits), addr + blockcnt*b.Blocksize})
							}
							zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, nowblockcnt-1)
							b.df.WriteAt(blockbuf, addr)
							return nil
						} else {
							//不truncate,直接写回去
							return nil
						}
					} else {
						staddr := addr + blockcnt*b.Blocksize - back
						edaddr := addr + blockcnt*b.Blocksize
						if staddr%b.Blocksize != 0 {
							bufed := staddr % b.Blocksize
							staddr = staddr - staddr%b.Blocksize
							if staddr == addr {
								cped := led(blockbuf[bufed:])
								if cped > led(pdata) {
									cped = led(pdata)
								}
								copy(blockbuf[bufed:], pdata[:cped])
								pdata = pdata[cped:]
							} else {
								blockbuf1 := make([]byte, b.Blocksize)
								b.df.ReadAt(blockbuf1, staddr)
								cped := led(blockbuf1[bufed:])
								if cped > led(pdata) {
									cped = led(pdata)
								}
								copy(blockbuf1[bufed:], pdata[:cped])
								pdata = pdata[cped:]
								b.df.WriteAt(blockbuf1, staddr)
							}
							staddr += b.Blocksize
						}
						b.df.WriteAt(pdata[:edaddr-staddr], staddr)
						pdata = pdata[edaddr-staddr:]
						addrwrote, er := b.WriteAll(pdata)
						if er != nil {
							return er
						}
						zsn[int64](blockbuf, 0, b.AttrBits, 1)
						zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrwrote)
						_, er = b.df.WriteAt(blockbuf, addr)
						return er
					}
				} else {
					return b.Append(inaddr, append(make([]byte, pos-(curpos+addr_or_size)), pdata...))
				}
			}
		case 1:
			if pos < curpos+blockcnt*b.Blocksize-b.AttrAddrBknBtn {
				back := curpos + blockcnt*b.Blocksize - b.AttrAddrBknBtn - pos
				if led(pdata) <= back {
					staddr := addr + blockcnt*b.Blocksize - back
					edaddr := addr + blockcnt*b.Blocksize - back + led(pdata)
					dsize := edaddr - (addr + b.AttrAddrBknBtn)
					if staddr%b.Blocksize != 0 || staddr == addr {
						bufed := staddr % b.Blocksize
						staddr = staddr - staddr%b.Blocksize
						if staddr == addr {
							cped := led(blockbuf[bufed:])
							if cped > led(pdata) {
								cped = led(pdata)
							}
							copy(blockbuf[bufed:], pdata[:cped])
							pdata = pdata[cped:]
							b.df.WriteAt(blockbuf, addr)
						} else {
							b.df.ReadAt(blockbuf, staddr)
							cped := led(blockbuf[bufed:])
							if cped > led(pdata) {
								cped = led(pdata)
							}
							copy(blockbuf[bufed:], pdata[:cped])
							pdata = pdata[cped:]
							b.df.WriteAt(blockbuf, staddr)
						}
						staddr += b.Blocksize
					}
					if edaddr%b.Blocksize != 0 {
						bufed := edaddr % b.Blocksize
						edaddr = edaddr - edaddr%b.Blocksize
						blockbuf1 := make([]byte, b.Blocksize)
						b.df.ReadAt(blockbuf1, edaddr)
						cpst := led(pdata) - bufed
						if cpst >= 0 { //开始结束在同一块中会负数无效
							if cpst > led(pdata) {
								cpst = led(pdata)
							}
							copy(blockbuf1[:bufed], pdata[cpst:])
							if cpst < led(pdata) {
								b.df.WriteAt(blockbuf1, edaddr)
							}
						}
					}
					if edaddr-staddr >= 0 && edaddr-staddr <= led(pdata) {
						b.df.WriteAt(pdata[:edaddr-staddr], staddr)
					}
					if truncate {
						freeaddr1(addr_or_size)
						zsn[int64](blockbuf, 0, b.AttrBits, 0)
						zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, dsize)
						nowblockcnt := dDivCeil(b.AttrAddrBknBtn+dsize, b.Blocksize)
						if blockcnt-nowblockcnt == 1 {
							b.FreeAll([]int64{addr + blockcnt*b.Blocksize - b.Blocksize})
						} else if blockcnt-nowblockcnt > 1 {
							b.FreeAll([]int64{(addr + blockcnt*b.Blocksize - (blockcnt-nowblockcnt)*b.Blocksize) | (1 << b.AddrBits), addr + blockcnt*b.Blocksize})
						}
						zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, nowblockcnt-1)
						b.df.WriteAt(blockbuf, addr)
						return nil
					} else {
						//不truncate,直接写回去
						return nil
					}
				} else {
					staddr := addr + blockcnt*b.Blocksize - back
					edaddr := addr + blockcnt*b.Blocksize
					if staddr%b.Blocksize != 0 {
						bufed := staddr % b.Blocksize
						staddr = staddr - staddr%b.Blocksize
						if staddr == addr {
							cped := led(blockbuf[bufed:])
							if cped > led(pdata) {
								cped = led(pdata)
							}
							copy(blockbuf[bufed:], pdata[:cped])
							pdata = pdata[cped:]
							b.df.WriteAt(blockbuf, addr)
						} else {
							blockbuf1 := make([]byte, b.Blocksize)
							b.df.ReadAt(blockbuf1, staddr)
							cped := led(blockbuf1[bufed:])
							if cped > led(pdata) {
								cped = led(pdata)
							}
							copy(blockbuf1[bufed:], pdata[:cped])
							pdata = pdata[cped:]
							b.df.WriteAt(blockbuf1, staddr)
						}
						staddr += b.Blocksize
					}
					b.df.WriteAt(pdata[:edaddr-staddr], staddr)
					pdata = pdata[edaddr-staddr:]
				}
			}
			curpos += blockcnt*b.Blocksize - b.AttrAddrBknBtn
			addr = addr_or_size
		default:
			ppr("位置链块头部标记")
		}
	}
	ppr("不可能运行到的位置", inaddr, len(data))
	return nil
}

// data多大读取多少
func (b *BlockDb) ReadAt(inaddr, pos int64, data []byte) (outdata []byte, er error) {
	//这种方式不是安全的写,中途断电可能数据错误
	if inaddr <= 0 {
		return nil, e("数据地址不可能小于等于0")
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	curpos := d0
	pdata := data
	buf := make([]byte, 256*1024)
	blockbuf1 := make([]byte, b.Blocksize)
	for {
		b.df.ReadAt(blockbuf, addr)
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b1
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
		blockcnt := zgn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8) + 1
		switch attr {
		case 0: //表示最后一块;
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				if pos <= curpos+addr_or_size {
					i := d0
					for ; i < led(pdata) && b.AttrAddrBknBtn+i < b.AttrAddrBknBtn+addr_or_size; i += 1 {
						pdata[i] = blockbuf[b.AttrAddrBknBtn+i]
					}
					pdata = pdata[i:]
					return data[:len(data)-len(pdata)], nil
				} else {
					return data[:0], nil
				}
			} else {
				blockcnt := dDivCeil(addr_or_size, b.Blocksize)
				if pos <= curpos+addr_or_size {
					back := curpos + blockcnt*b.Blocksize - pos
					staddr := addr + blockcnt*b.Blocksize - back
					var edaddr int64
					if led(pdata) <= back {
						edaddr = addr + blockcnt*b.Blocksize - back + led(pdata)
					} else {
						edaddr = addr + addr_or_size
					}
					if staddr%b.Blocksize != 0 {
						bufed := staddr % b.Blocksize
						staddr = staddr - staddr%b.Blocksize
						if staddr == addr {
							i := d0
							for ; i < led(pdata) && bufed+i < b.Blocksize; i += 1 {
								pdata[i] = blockbuf[bufed+i]
							}
							pdata = pdata[i:]
						} else {
							b.df.ReadAt(blockbuf1, staddr)
							i := d0
							for ; i < led(pdata) && bufed+i < b.Blocksize; i += 1 {
								pdata[i] = blockbuf1[bufed+i]
							}
							pdata = pdata[i:]
						}
						staddr += b.Blocksize
					}
					if edaddr%b.Blocksize != 0 && edaddr%b.Blocksize != edaddr {
						bufed := edaddr % b.Blocksize
						edaddr = edaddr - edaddr%b.Blocksize
						blockbuf1 := make([]byte, b.Blocksize)
						b.df.ReadAt(blockbuf1, edaddr)
						i := d0
						for ; i < led(pdata) && b.AttrAddrBknBtn+i < bufed; i += 1 {
							pdata[i] = blockbuf1[b.AttrAddrBknBtn+i]
						}
						pdata = pdata[i:]
					}
					for st := staddr; st < edaddr; st += 256 * 1024 {
						rdlen := d(256 * 1024)
						if edaddr-st < 256*1024 {
							rdlen = edaddr - st
						}
						b.df.ReadAt(buf[:rdlen], staddr)
						i := d0
						for ; i < led(pdata) && i < rdlen; i += 1 {
							pdata[i] = buf[i]
						}
						pdata = pdata[i:]
						if len(pdata) == 0 {
							break
						}
					}
					return data[:len(data)-len(pdata)], nil
				} else {
					return data[:0], nil
				}
			}
		case 1: //表示
			if pos < curpos+blockcnt*b.Blocksize-b.AttrAddrBknBtn {
				back := curpos + blockcnt*b.Blocksize - b.AttrAddrBknBtn - pos
				staddr := addr + blockcnt*b.Blocksize - back
				var edaddr int64
				if led(pdata) <= back {
					edaddr = addr + blockcnt*b.Blocksize - back + led(pdata)
				} else {
					edaddr = addr + blockcnt*b.Blocksize
				}
				if staddr%b.Blocksize != 0 {
					bufed := staddr % b.Blocksize
					staddr = staddr - staddr%b.Blocksize
					if staddr == addr {
						i := d0
						for ; i < led(pdata) && bufed+i < b.Blocksize; i += 1 {
							pdata[i] = blockbuf[bufed+i]
						}
						pdata = pdata[i:]
					} else {
						b.df.ReadAt(blockbuf1, staddr)
						i := d0
						for ; i < led(pdata) && bufed+i < b.Blocksize; i += 1 {
							pdata[i] = blockbuf1[bufed+i]
						}
						pdata = pdata[i:]
					}
					staddr += b.Blocksize
				}
				if edaddr%b.Blocksize != 0 && edaddr%b.Blocksize != edaddr {
					bufed := edaddr % b.Blocksize
					edaddr = edaddr - edaddr%b.Blocksize
					blockbuf1 := make([]byte, b.Blocksize)
					b.df.ReadAt(blockbuf1, edaddr)
					i := d0
					for ; i < led(pdata) && b.AttrAddrBknBtn+i < bufed; i += 1 {
						pdata[i] = blockbuf1[b.AttrAddrBknBtn+i]
					}
					pdata = pdata[i:]
				}
				for st := staddr; st < edaddr; st += 256 * 1024 {
					rdlen := d(256 * 1024)
					if edaddr-st < 256*1024 {
						rdlen = edaddr - st
					}
					b.df.ReadAt(buf[:rdlen], staddr)
					i := d0
					for ; i < led(pdata) && i < rdlen; i += 1 {
						pdata[i] = buf[i]
					}
					pdata = pdata[i:]
					if len(pdata) == 0 {
						break
					}
				}
				if led(pdata) <= back {
					return data[:len(data)-len(pdata)], nil
				}
			}
			curpos += blockcnt*b.Blocksize - b.AttrAddrBknBtn
			addr = addr_or_size
		default:
			ppr("位置链块头部标记")
		}
	}
	ppr("不可能运行到的位置", inaddr, len(data))
	return data[:0], nil
}

func (b *BlockDb) FreeByAddr(inaddr int64) (er error) {
	if inaddr == 0 || inaddr == dmi || inaddr == dma {
		return er
	}
	if inaddr < 0 {
		inaddr = dabs(inaddr)
	}
	if inaddr&(1<<b.AddrBits) != 0 {
		inaddr &^= 1 << b.AddrBits
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	addrs := []int64{}
	for {
		b.df.ReadAt(blockbuf, addr)
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b1
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
		blockcnt := zgn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8)
		switch attr {
		case 0:
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				addrs = append(addrs, dabs(addr))
				return b.FreeAll(addrs)
			} else {
				addrs = append(addrs, dabs(addr)|(1<<b.AddrBits))
				addrs = append(addrs, dabs(addr)+blockcnt*b.Blocksize)
				return b.FreeAll(addrs)
			}
		case 1:
			addrs = append(addrs, dabs(addr)|(1<<b.AddrBits))
			addrs = append(addrs, dabs(addr)+blockcnt*b.Blocksize)
			addr = addr_or_size
		default:
			ppr("未知属性值")
		}
	}
	ppr("不可能运行到的位置", inaddr)
	return e("不可能运行到的位置", inaddr)
}

// 池块链头部:前部地址+后部地址+数据;
func (b *BlockDb) NewFixSizePool(fixsize, addr, blockbufpos int64) (pb *BlockDbFixSizePool) {
	pb = &BlockDbFixSizePool{block: b, blockbuf: make([]byte, b.Blocksize), fixsize: fixsize, addr: addr, blockbufpos: b.TwoAddrBtn}
	if pb.addr > 0 {
		b.df.ReadAt(pb.blockbuf, pb.addr)
		pb.blockbufpos = blockbufpos
	}
	return pb
}

type BlockDbFixSizePool struct {
	block       *BlockDb
	addr        int64
	fixsize     int64
	blockbuf    []byte
	blockbufpos int64
}

// 会存data前fixsize;
func (pb *BlockDbFixSizePool) Put(data []byte) (ok error) {
	if led(data) != pb.fixsize {
		ppr("put 数据大小错误", len(data), "fixsize", pb.fixsize)
		return e("put 数据大小错误", len(data), "fixsize", pb.fixsize)
	}
	if pb.addr > 0 && pb.blockbufpos+led(data) <= pb.block.Blocksize {
		copy(pb.blockbuf[pb.blockbufpos:], data[:pb.fixsize])
		pb.blockbufpos += pb.fixsize
		return nil
	} else {
		nextaddr := zgn[int64](pb.blockbuf, pb.block.AddrBits, pb.block.AddrBits*2)
		if nextaddr == 0 {
			addr, er := pb.block.NewBlockDbAddr(pb.block.Blocksize)
			if er != nil {
				return er
			}
			zsn[int64](pb.blockbuf, pb.block.AddrBits, pb.block.AddrBits*2, addr)
			pb.block.df.WriteAt(pb.blockbuf, pb.addr)
			zsn[int64](pb.blockbuf, 0, pb.block.AddrBits, pb.addr)
			zsn[int64](pb.blockbuf, pb.block.AddrBits, pb.block.AddrBits*2, 0)
			pb.addr = addr
			pb.blockbufpos = pb.block.TwoAddrBtn
			copy(pb.blockbuf[pb.blockbufpos:], data[:pb.fixsize])
			pb.blockbufpos += pb.fixsize
			return nil
		} else {
			pb.block.df.WriteAt(pb.blockbuf, pb.addr)
			pb.block.df.ReadAt(pb.blockbuf, nextaddr)
			pb.addr = nextaddr
			pb.blockbufpos = pb.block.TwoAddrBtn
			copy(pb.blockbuf[pb.blockbufpos:], data[:pb.fixsize])
			pb.blockbufpos += pb.fixsize
			return nil
		}
	}
	return e("不可能运行位置错误")
}

func (pb *BlockDbFixSizePool) Get() (data []byte) {
	if pb.blockbufpos-pb.fixsize >= pb.block.TwoAddrBtn {
		data = pb.blockbuf[pb.blockbufpos-pb.fixsize : pb.blockbufpos]
		pb.blockbufpos -= pb.fixsize
		return data
	} else {
		preaddr := zgn[int64](pb.blockbuf, 0, pb.block.AddrBits)
		if preaddr != 0 {
			pb.block.df.ReadAt(pb.blockbuf, preaddr)
			pb.blockbufpos = d((pb.block.Blocksize-pb.block.TwoAddrBtn)/pb.fixsize) * pb.fixsize
			data = pb.blockbuf[pb.blockbufpos-pb.fixsize : pb.blockbufpos]
			pb.blockbufpos -= pb.fixsize
			return data
		}
		return nil
	}
}

// buf input nil for init buf and bufpos;
func (pb *BlockDbFixSizePool) VGet(buf *[]byte, bufpos []int64) (data []byte) {
	if *buf == nil {
		*buf = make([]byte, len(pb.blockbuf))
		bufpos = make([]int64, 1)
	}
	if bufpos[0]-pb.fixsize >= pb.block.TwoAddrBtn {
		data = (*buf)[bufpos[0]-pb.fixsize : bufpos[0]]
		bufpos[0] -= pb.fixsize
		return data
	} else {
		preaddr := zgn[int64](*buf, 0, pb.block.AddrBits)
		if preaddr != 0 {
			pb.block.df.ReadAt(*buf, preaddr)
			bufpos[0] = d((pb.block.Blocksize-pb.block.TwoAddrBtn)/pb.fixsize) * pb.fixsize
			data = (*buf)[bufpos[0]-pb.fixsize : bufpos[0]]
			bufpos[0] -= pb.fixsize
			return data
		}
		return nil
	}
}

func (pb *BlockDbFixSizePool) Sync() (er error) {
	_, er = pb.block.df.WriteAt(pb.blockbuf, pb.addr)
	return er
}

func UserAgentRand() string {
	var useragent string
	if rand.Intn(2) == 0 {
		useragent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/" + Is(rand.Intn(537)) + "." + Is(rand.Intn(500)) + " (KHTML, like Gecko) Chrome/" + Is(rand.Intn(100)) + ".0." + Is(rand.Intn(4896)) + "." + Is(rand.Intn(500)) + " Safari/" + Is(rand.Intn(537)) + "." + Is(rand.Intn(36)) + " Edg/" + Is(rand.Intn(100)) + ".0." + Is(rand.Intn(1185)) + "." + Is(rand.Intn(500)) + ""
	} else {
		useragent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:" + Is(49+rand.Intn(87)) + ".0) Gecko/20100101 Firefox/" + Is(49+rand.Intn(87)) + "." + Is(rand.Intn(500)) + ""
	}
	ipr("useragent", useragent)
	return useragent //"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:136.0) Gecko/20100101 Firefox/136.0"
}

func FileSha1(filepath string) (sh1str string) {
	ff, ffe := os.OpenFile(filepath, os.O_RDONLY, 0666)
	if ffe == nil {
		npos, npose := ff.Seek(0, os.SEEK_END)
		if npose == nil {
			ff.Seek(0, os.SEEK_SET)
			buf := make([]byte, 102400)
			sh1 := sha1.New()
			for i := int64(0); i < npos; i += 102400 {
				n, ne := ff.Read(buf)
				if ne != nil {
					break
				}
				sh1.Write(buf[:n])
			}
			sh1str = fmt.Sprintf("%x", sh1.Sum(nil))
		}
		ff.Close()
	}
	return sh1str
}

func DirSha1(srcdir string, filesha1m map[string]string) error {
	srcdir = distd(srcdir)
	return dirSha1Inner(srcdir, srcdir, filesha1m)
}
func dirSha1Inner(srcroot, curssrcdir string, filesha1m map[string]string) error {
	srcsubs, _ := os.ReadDir(curssrcdir)
	if len(srcsubs) > 0 {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			if subfi.IsDir() {
				dirSha1Inner(srcroot, curssrcdir+subfi.Name()+"/", filesha1m)
			} else {
				srcfp := curssrcdir + subfi.Name()
				//subfp := srcfp[len(srcroot):]
				sa1 := FileSha1(srcfp)
				filesha1m[srcfp] = sa1
			}
		}
	}
	return nil
}

func DirCmp(dir1, dir2 string) (notin2, notin1, cttnotsame []string) {
	sha1m1 := make(map[string]string)
	sha1m2 := make(map[string]string)
	DirSha1(dir1, sha1m1)
	DirSha1(dir2, sha1m2)
	//移除一样的
	samekeys := []string{}
	for k, v := range sha1m1 {
		if v == sha1m2[k] {
			samekeys = append(samekeys, k)
			delete(sha1m2, k)
		}
	}
	for _, key := range samekeys {
		delete(sha1m1, key)
	}
	//1在2中没有
	notin2 = []string{}
	for k, _ := range sha1m1 {
		_, be := sha1m2[k]
		if be == false {
			notin2 = append(notin2, k)
		}
	}
	sort.Strings(notin2)
	//2在1中没有
	notin1 = []string{}
	for k, _ := range sha1m2 {
		_, be := sha1m1[k]
		if be == false {
			notin1 = append(notin1, k)
		}
	}
	sort.Strings(notin1)
	//内容不一样
	cttnotsame = []string{}
	for k, v := range sha1m2 {
		v1, be := sha1m1[k]
		if be && v != v1 {
			cttnotsame = append(cttnotsame, k)
		}
	}
	sort.Strings(cttnotsame)
	return notin2, notin1, cttnotsame
}

func DirCmpOutFull(dir1, dir2 string) (notin2, notin1, cttnotsame []string) {
	dir1 = distd(dir1)
	dir2 = distd(dir2)
	sha1m1 := make(map[string]string)
	sha1m2 := make(map[string]string)
	DirSha1(dir1, sha1m1)
	DirSha1(dir2, sha1m2)
	//移除一样的
	samekeys := []string{}
	for k, v := range sha1m1 {
		if v == sha1m2[dir2+k[len(dir1):]] {
			samekeys = append(samekeys, k)
			delete(sha1m2, dir2+k[len(dir1):])
		}
	}
	for _, key := range samekeys {
		delete(sha1m1, key)
	}
	//1在2中没有
	notin2 = []string{}
	for k, _ := range sha1m1 {
		_, be := sha1m2[dir2+k[len(dir1):]]
		if be == false {
			notin2 = append(notin2, k)
		}
	}
	sort.Strings(notin2)
	//2在1中没有
	notin1 = []string{}
	for k, _ := range sha1m2 {
		_, be := sha1m1[dir1+k[len(dir2):]]
		if be == false {
			notin1 = append(notin1, k)
		}
	}
	sort.Strings(notin1)
	//内容不一样
	cttnotsame = []string{}
	for k, v := range sha1m2 {
		v1, be := sha1m1[dir1+k[len(dir2):]]
		if be && v != v1 {
			cttnotsame = append(cttnotsame, k+"\t"+dir1+k[len(dir2):])
		}
	}
	sort.Strings(cttnotsame)
	return notin2, notin1, cttnotsame
}

func DirCmpOutFullFile(dir1, dir2, savepath string) (notin2, notin1, cttnotsame []string) {
	notin2, notin1, cttnotsame = DirCmpOutFull(dir1, dir2)
	result := "1在2中没有:\n" + strings.Join(notin2, "\n") + "\n"
	result += "2在1中没有:\n" + strings.Join(notin1, "\n") + "\n"
	result += "内容不一样:\n" + strings.Join(cttnotsame, "\n") + "\n"
	ff, _ := os.OpenFile(savepath, os.O_CREATE|os.O_TRUNC, 0666)
	ff.Write(z(result))
	ff.Close()
	return notin2, notin1, cttnotsame
}

func FileIndentLinesTrimLineUnique(file1 string) (lines []string) {
	return BytesIndentLinesTrimLineUnique(fir(file1))
}
func BytesIndentLinesTrimLineUnique(strlines1 []byte) (lines []string) {
	return StringsIndentLinesTrimLineUnique(ssp(s(strlines1), "\n"))
}
func StringsIndentLinesTrimLineUnique(lines1 []string) (lines []string) {
	lines1m := make(map[string]bool)
	for _, li := range lines1 {
		_, be := lines1m[strs(li)]
		if be == false {
			lines1m[strs(li)] = true
			lines = append(lines, li)
		}
	}
	return lines
}

func FileLinesStatItemCount(file1 string) (itemcntm map[string]int) {
	return BytesLinesStatItemCount(fir(file1))
}
func BytesLinesStatItemCount(strlines1 []byte) (itemcntm map[string]int) {
	return StringLinesStatItemCount(s(strlines1))
}
func StringLinesStatItemCount(strlines1 string) (itemcntm map[string]int) {
	lines1 := ssp(strlines1, "\n")
	return StringsStatItemCount(lines1)
}
func StringsStatItemCount(lines1 []string) (itemcntm map[string]int) {
	for _, li := range lines1 {
		_, be := itemcntm[li]
		if be {
			itemcntm[li] += 1
		} else {
			itemcntm[li] = 1
		}
	}
	return itemcntm
}

func FileLinesUnique(file1 string) (items []string) {
	return BytesLinesUnique(fir(file1))
}
func BytesLinesUnique(strlines1 []byte) (items []string) {
	return StringLinesUnique(s(strlines1))
}
func StringLinesUnique(strlines1 string) (items []string) {
	lines1 := ssp(strlines1, "\n")
	return StringsUnique(lines1)
}
func StringsUnique(lines1 []string) (items []string) {
	lines1m := make(map[string]bool)
	for _, li := range lines1 {
		_, be := lines1m[li]
		if be == false {
			lines1m[li] = true
			items = append(items, li)
		}
	}
	return items
}

func FileLinesSortUnique(file1 string) (items []string) {
	return BytesLinesSortUnique(fir(file1))
}
func BytesLinesSortUnique(strlines1 []byte) (items []string) {
	return StringLinesSortUnique(s(strlines1))
}
func StringLinesSortUnique(strlines1 string) (items []string) {
	lines1 := ssp(strlines1, "\n")
	return StringsSortUnique(lines1)
}
func StringsSortUnique(lines1 []string) (items []string) {
	sort.Strings(lines1)
	pre := ""
	for _, li := range lines1 {
		if pre != li {
			pre = li
			items = append(items, li)
		}
	}
	return items
}

func FileLinesRegexMatchDeleteUnique(file1, regex string) (items []string) {
	return BytesLinesRegexMatchDeleteUnique(fir(file1), regex)
}
func BytesLinesRegexMatchDeleteUnique(strlines1 []byte, regex string) (items []string) {
	return StringLinesRegexMatchDeleteUnique(s(strlines1), regex)
}
func StringLinesRegexMatchDeleteUnique(strlines1 string, regex string) (items []string) {
	lines1 := ssp(strlines1, "\n")
	return StringsRegexMatchDeleteUnique(lines1, regex)
}
func StringsRegexMatchDeleteUnique(lines1 []string, regex string) (items []string) {
	re, ree := regexp.Compile(regex)
	if ree != nil {
		wpr(ree)
		return
	}
	itemm := make(map[string]bool)
	for _, li := range lines1 {
		listr := str(li, "\r\n\t")
		if re.MatchString(listr) == false {
			if itemm[listr] == false {
				itemm[listr] = true
				items = append(items, listr)
			}
		}
	}
	return items
}

func FileLinesRegexMatchReserveUnique(file1, regex string) (items []string) {
	return BytesLinesRegexMatchReserveUnique(fir(file1), regex)
}
func BytesLinesRegexMatchReserveUnique(strlines1 []byte, regex string) (items []string) {
	return StringLinesRegexMatchReserveUnique(s(strlines1), regex)
}
func StringLinesRegexMatchReserveUnique(strlines1 string, regex string) (items []string) {
	lines1 := ssp(strlines1, "\n")
	return StringsRegexMatchReserveUnique(lines1, regex)
}
func StringsRegexMatchReserveUnique(lines1 []string, regex string) (items []string) {
	re, ree := regexp.Compile(regex)
	if ree != nil {
		wpr(ree)
		return
	}
	itemm := make(map[string]bool)
	for _, li := range lines1 {
		listr := str(li, "\r\n\t")
		if re.MatchString(listr) {
			if itemm[listr] == false {
				items = append(items, listr)
				itemm[listr] = true
			}
		}
	}
	return items
}

func FileLinesCompare(file1, file2 string) (notin2, notin1, sames []string) {
	return BytesLinesCompare(fir(file1), fir(file2))
}
func BytesLinesCompare(strlines1, strlines2 []byte) (notin2, notin1, sames []string) {
	return StringLinesCompare(s(strlines1), s(strlines2))
}
func StringLinesCompare(strlines1, strlines2 string) (notin2, notin1, sames []string) {
	lines1 := ssp(strlines1, "\n")
	lines2 := ssp(strlines2, "\n")
	return StringsCompare(lines1, lines2)
}
func StringsCompare(lines1, lines2 []string) (notin2, notin1, sames []string) {
	lines1m := make(map[string]bool)
	for _, li := range lines1 {
		li = strs(li)
		lines1m[li] = true
	}
	lines2m := make(map[string]bool)
	for _, li := range lines2 {
		li = strs(li)
		lines2m[li] = true
	}
	for li, _ := range lines1m {
		_, be := lines2m[li]
		if be == true {
			sames = append(sames, li)
		}
	}
	for li, _ := range lines1m {
		_, be := lines2m[li]
		if be == false {
			notin2 = append(notin2, li)
		}
	}
	for li, _ := range lines2m {
		_, be := lines1m[li]
		if be == false {
			notin1 = append(notin1, li)
		}
	}
	sort.Strings(notin2)
	sort.Strings(notin1)
	sort.Strings(sames)
	return notin2, notin1, sames
}

func FileLinesRemoveRepeat(filepath string) (uniquelines []string) {
	ctt := fir(filepath)
	return StringLinesRemoveRepeat(s(ctt))
}
func StringLinesRemoveRepeat(lines string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRemoveRepeat(lis)
}
func StringsRemoveRepeat(lis []string) (uniquelines []string) {
	linem := make(map[string]bool)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			linem[li] = true
		}
	}
	for k, _ := range linem {
		uniquelines = append(uniquelines, k)
	}
	sort.Strings(uniquelines)
	return uniquelines
}

func FileLinesRemoveRepeatSort(filepath string) (sotedlines []string) {
	ctt := fir(filepath)
	return StringLinesRemoveRepeatSor(s(ctt))
}
func StringLinesRemoveRepeatSor(lines string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRemoveRepeatSor(lis)
}
func StringsRemoveRepeatSor(lis []string) (uniquelines []string) {
	for _, k := range lis {
		uniquelines = append(uniquelines, k)
	}
	sort.Strings(uniquelines)
	return uniquelines
}

func FileLinesRegexFilter(filepath, regex string) (filteredlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexFilter(s(ctt), regex)
}
func StringLinesRegexFilter(lines, regex string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRegexFilter(lis, regex)
}
func StringsRegexFilter(lis []string, regex string) (filteredlines []string) {
	re := regexp.MustCompile(regex)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			if re.MatchString(li) {
				filteredlines = append(filteredlines, li)
			}
		}
	}
	return filteredlines
}

func FileLinesRegexFilterSort(filepath, regex string) (filteredlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexFilterSor(s(ctt), regex)
}
func StringLinesRegexFilterSor(lines, regex string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRegexFilterSor(lis, regex)
}
func StringsRegexFilterSor(lis []string, regex string) (filteredlines []string) {
	re := regexp.MustCompile(regex)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			if re.MatchString(li) {
				filteredlines = append(filteredlines, li)
			}
		}
	}
	sort.Strings(filteredlines)
	return filteredlines
}

func FileLinesRegexRemove(filepath, regex string) (afterremovedlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexRemove(s(ctt), regex)
}
func StringLinesRegexRemove(lines, regex string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRegexRemove(lis, regex)
}
func StringsRegexRemove(lis []string, regex string) (afterremovedlines []string) {
	re := regexp.MustCompile(regex)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			if !re.MatchString(li) {
				afterremovedlines = append(afterremovedlines, li)
			}
		}
	}
	return afterremovedlines
}


func FileLinesRegexReplace(regex, regexRepExp, filepath string) (rlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexReplace(regex, regexRepExp, s(ctt))
}
func StringLinesRegexReplace(regex, regexRepExp, lines string) (rlines []string) {
	lis := ssp(lines, "\n")
	return StringsLinesRegexRemove(regex, regexRepExp, lis)
}
func StringsLinesRegexRemove(regex, regexRepExp string, lis []string) (rlines []string) {
	for _, li:=range lis {
		li=srex(li,regex,regexRepExp,-1)
		if len(li)>0 {
			rlines=append(rlines, li)
		}
	}
	return rlines
}


func FileLinesRegexRemoveSort(filepath, regex string) (afterremovedlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexRemoveSor(s(ctt), regex)
}
func StringLinesRegexRemoveSor(lines, regex string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRegexFilterSor(lis, regex)
}
func StringsRegexRemoveSor(lis []string, regex string) (afterremovedlines []string) {
	re := regexp.MustCompile(regex)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			if !re.MatchString(li) {
				afterremovedlines = append(afterremovedlines, li)
			}
		}
	}
	sort.Strings(afterremovedlines)
	return afterremovedlines
}

func FileTableSortColumnGuessSep(filepath string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableSorColumnGuessSep(s(ctt), col)
}
func StringTableSorColumnGuessSep(stringtable string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableSorColumn(lis, sep, col)
}
func FileTableSortColumn(filepath, sep string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableSorColumn(s(ctt), sep, col)
}
func StringTableSorColumn(stringtable, sep string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableSorColumn(lis, sep, col)
}
func StringsTableSorColumn(lis []string, sep string, col int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableSorColumn(strtable, col)
}
func StrsTableSorColumn(strtable [][]string, col int) (table [][]string) {
	return StrTableSor(strtable, col)
}

// sort any slice;变为非递归应该更快
func StrTableSor(v [][]string, col int) (o [][]string) {
	if len(v) < 1 {
		return o
	}
	left := 0
	right := len(v) - 1
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && scmp(v[j][col], temp[col]) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && scmp(v[i][col], temp[col]) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		StrTableSor(v[left:p], col)
	}
	if right-p > 1 {
		StrTableSor(v[p+1:right+1], col)
	}
	return v
}

func FileTableRegexFilterGuessSep(filepath, regex string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableRegexFilterGuessSep(s(ctt), regex, col)
}
func StringTableRegexFilterGuessSep(stringtable, regex string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableRegexFilter(lis, sep, regex, col)
}
func FileTableRegexFilter(filepath, sep, regex string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableRegexFilter(s(ctt), sep, regex, col)
}
func StringTableRegexFilter(stringtable, sep, regex string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableRegexFilter(lis, sep, regex, col)
}
func StringsTableRegexFilter(lis []string, sep, regex string, col int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableRegexFilter(strtable, regex, col)
}
func StrsTableRegexFilter(strtable [][]string, regex string, col int) (table [][]string) {
	re := regexp.MustCompile(regex)
	for _, row := range strtable {
		if re.MatchString(row[col]) {
			table = append(table, row)
		}
	}
	return table
}

func FileTableRegexRemoveGuessSep(filepath, regex string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableRegexRemoveGuessSep(s(ctt), regex, col)
}
func StringTableRegexRemoveGuessSep(stringtable, regex string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableRegexRemove(lis, sep, regex, col)
}
func FileTableRegexRemove(filepath, sep, regex string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableRegexRemove(s(ctt), sep, regex, col)
}
func StringTableRegexRemove(stringtable, sep, regex string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableRegexRemove(lis, sep, regex, col)
}
func StringsTableRegexRemove(lis []string, sep, regex string, col int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableRegexRemove(strtable, regex, col)
}
func StrsTableRegexRemove(strtable [][]string, regex string, col int) (table [][]string) {
	re := regexp.MustCompile(regex)
	for _, row := range strtable {
		if !re.MatchString(row[col]) {
			table = append(table, row)
		}
	}
	return table
}

func FileTableDeleteColumnGuessSep(filepath string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableDeleteColumnGuessSep(s(ctt), col)
}
func StringTableDeleteColumnGuessSep(stringtable string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableDeleteColumn(lis, sep, col)
}
func FileTableDeleteColumn(filepath, sep string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableDeleteColumn(s(ctt), sep, col)
}
func StringTableDeleteColumn(stringtable, sep string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableDeleteColumn(lis, sep, col)
}
func StringsTableDeleteColumn(lis []string, sep string, col int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableDeleteColumn(strtable, col)
}
func StrsTableDeleteColumn(strtable [][]string, col int) (table [][]string) {
	for _, row := range strtable {
		var newrow []string
		for i := 0; i < len(row); i += 1 {
			if i != col {
				newrow = append(newrow, row[i])
			}
		}
		table = append(table, newrow)
	}
	return table
}

func FileTableExchangeColumnGuessSep(filepath string, colfrom, colto int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableExchangeColumnGuessSep(s(ctt), colfrom, colto)
}
func StringTableExchangeColumnGuessSep(stringtable string, colfrom, colto int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableExchangeColumn(lis, sep, colfrom, colto)
}
func FileTableExchangeColumn(filepath, sep string, colfrom, colto int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableExchangeColumn(s(ctt), sep, colfrom, colto)
}
func StringTableExchangeColumn(stringtable, sep string, colfrom, colto int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableExchangeColumn(lis, sep, colfrom, colto)
}
func StringsTableExchangeColumn(lis []string, sep string, colfrom, colto int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableExchangeColumn(strtable, colfrom, colto)
}
func StrsTableExchangeColumn(strtable [][]string, colfrom, colto int) (table [][]string) {
	for _, row := range strtable {
		var from string = row[colfrom]
		var newrow []string
		for i := 0; i < len(row); i += 1 {
			if i == colfrom {

			} else if i == colto {
				newrow = append(newrow, from)
				newrow = append(newrow, row[i])
			} else {
				newrow = append(newrow, row[i])
			}
		}
		table = append(table, newrow)
	}
	return table
}

func StringsSave(sslice []string, savepath string) error {
	return fiw(savepath, strings.Join(sslice, "\n"))
}

func StringTableSave(stable [][]string, sep, savepath string) error {
	ff, ffe := os.OpenFile(savepath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if ffe != nil {
		return ffe
	}
	defer ff.Close()
	for _, row := range stable {
		ff.Write(z(strings.Join(row, sep) + "\n"))
	}
	return ffe
}

// tab sep key value
func FileKeyValFindNoVal(filepath string) (novalkeys []string) {
	ctt := fir(filepath)
	return StringKeyValFindNoVal(s(ctt))
}
func StringKeyValFindNoVal(ctt string) (novalkeys []string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValFindNoVal(lis)
}
func StringsKeyValFindNoVal(lis []string) (novalkeys []string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	novalkeysm := make(map[string]bool)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti == -1 {
				_, be := kvm[li]
				if be == false {
					novalkeysm[li] = false
				}
			}
		}
	}
	for key, _ := range novalkeysm {
		novalkeys = append(novalkeys, key)
	}
	sort.Strings(novalkeys)
	return novalkeys
}

// tab sep key value
func FileKeyValAllValUnique(filepath string) (novalkeys []string) {
	ctt := fir(filepath)
	return StringKeyValAllValUnique(s(ctt))
}
func StringKeyValAllValUnique(ctt string) (novalkeys []string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValAllValUnique(lis)
}
func StringsKeyValAllValUnique(lis []string) (valunique []string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	allvalm := make(map[string]bool)
	for _, val := range kvm {
		val = strs(val)
		if val != "" {
			allvalm[val] = true
		}
	}
	for key, _ := range allvalm {
		valunique = append(valunique, key)
	}
	sort.Strings(valunique)
	return valunique
}

// tab sep key value
func FileKeyValAllKeyVal(filepath string) (novalkeys [][]string) {
	ctt := fir(filepath)
	return StringKeyValAllKeyVal(s(ctt))
}
func StringKeyValAllKeyVal(ctt string) (novalkeys [][]string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValAllKeyVal(lis)
}
func StringsKeyValAllKeyVal(lis []string) (allkeyval [][]string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	for key, val := range kvm {
		allkeyval = append(allkeyval, []string{key, val})
	}
	StrTableSor(allkeyval, 0)
	return allkeyval
}

// tab sep key value
func FileKeyValReverseKeyValueSamePre(filepath string) (novalkeys [][]string) {
	ctt := fir(filepath)
	return StringKeyValReverseKeyValueSamePre(s(ctt))
}
func StringKeyValReverseKeyValueSamePre(ctt string) (novalkeys [][]string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValReverseKeyValueSamePre(lis)
}
func StringsKeyValReverseKeyValueSamePre(lis []string) (allkeyval [][]string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	vkm := make(map[string][]string)
	for key, val := range kvm {
		_, be := vkm[val]
		if be {
			vkm[val] = append(vkm[val], key)
		} else {
			vkm[val] = []string{key}
		}
	}
	for key, val := range vkm {
		samecnt := StringsSameCnt(val...)
		pkg := strr(val[0][:samecnt], "a-zA-Z0-9_-")
		allkeyval = append(allkeyval, []string{key, pkg})
	}
	StrTableSor(allkeyval, 0)
	return allkeyval
}

// tab sep key value
func FileKeyValKeySamePre(filepath string) (novalkeys [][]string) {
	ctt := fir(filepath)
	return StringKeyValKeySamePre(s(ctt))
}
func StringKeyValKeySamePre(ctt string) (novalkeys [][]string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValKeySamePre(lis)
}
func StringsKeyValKeySamePre(lis []string) (allkeyval [][]string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	vkm := make(map[string][]string)
	for key, val := range kvm {
		_, be := vkm[val]
		if be {
			vkm[val] = append(vkm[val], key)
		} else {
			vkm[val] = []string{key}
		}
	}
	for key, val := range vkm {
		samecnt := StringsSameCnt(val...)
		pkg := strr(val[0][:samecnt], "a-zA-Z0-9_-")
		allkeyval = append(allkeyval, []string{pkg, key})
	}
	StrTableSor(allkeyval, 0)
	return allkeyval
}

// tab sep key value
func FileKeyValReverseKeyValue(filepath string) (novalkeys [][]string) {
	ctt := fir(filepath)
	return StringKeyValReverseKeyValue(s(ctt))
}
func StringKeyValReverseKeyValue(ctt string) (novalkeys [][]string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValReverseKeyValue(lis)
}
func StringsKeyValReverseKeyValue(lis []string) (allkeyval [][]string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	vkm := make(map[string][]string)
	for key, val := range kvm {
		_, be := vkm[val]
		if be {
			vkm[val] = append(vkm[val], key)
		} else {
			vkm[val] = []string{key}
		}
	}
	for key, val := range vkm {
		allkeyval = append(allkeyval, []string{key, strings.Join(val, "\t")})
	}
	StrTableSor(allkeyval, 0)
	return allkeyval
}

func DirSumSha256(dir string) (string, error) {
	// First pass: collect all files
	var filenames []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			filenames = append(filenames, path)
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("walk fs: %w", err)
	}

	// sort files for consistent ordering
	sort.Strings(filenames)

	// Second pass: hash file contents
	hasher := sha256.New()
	for _, filename := range filenames {
		f, err := os.Open(filename)
		if err != nil {
			return "", fmt.Errorf("open %s: %w", filename, err)
		}

		if _, err := io.Copy(hasher, f); err != nil {
			if err := f.Close(); err != nil {
				return "", fmt.Errorf("close: %s: %w", filename, err)
			}
			return "", fmt.Errorf("hash %s: %w", filename, err)
		}

		if err := f.Close(); err != nil {
			return "", fmt.Errorf("close %s: %w", filename, err)
		}
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

var EnPunctNoDotForRegex string = "~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,/' \t\r\n"

func CutSentence(sentence string, bEnLeterLowUpperSep bool) (words []string, wordsm map[string]int) {
	if wordm == nil {
		loadwordm()
	}
	// 分词用内部115万词汇,分词细; 返回无重复词汇Map;
	wordsm = make(map[string]int)
	var CnEnPunctSplitRe *regexp.Regexp = regexp.MustCompile("[" + EnPunctNoDotForRegex + CnPuncts + "]+")
	txtls := CnEnPunctSplitRe.Split(sentence, -1)
	for _, txt := range txtls {
		txtu := []rune(txt)
		tseg := []rune{}
		preid := -1
		for ti := 0; ti < len(txtu); ti += 1 {
			u := txtu[ti]
			if u == '\x00' {
				continue
			}
			if u == '-' {
				if len(tseg) > 0 {
					DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
					tseg = tseg[:0]
				}
				if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
					if ti-1 >= 0 && unicode.IsNumber(txtu[ti-1]) {

					} else {
						preid = 1
						tseg = append(tseg, u)
					}
				}
			} else if u == '.' {
				if preid == 1 {
					if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
						tseg = append(tseg, u)
					} else {
						if len(tseg) > 0 {
							DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
							tseg = tseg[:0]
						}
					}
				} else {
					if len(tseg) > 0 {
						DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
			} else if unicode.IsNumber(u) {
				if preid != 1 {
					if len(tseg) > 0 {
						DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 1
				tseg = append(tseg, u)
			} else if unicode.IsLower(u) || unicode.IsUpper(u) {
				if preid != 2 {
					if len(tseg) > 0 {
						DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 2
				tseg = append(tseg, u)
				if len(tseg) == 1 {
					if unicode.IsUpper(u) {
						hasnum := false
						var ti2 int
						for ti2 = ti + 1; ti2 < len(txtu); {
							if unicode.IsUpper(txtu[ti2]) {
								ti2 += 1
							} else if unicode.IsNumber(txtu[ti2]) {
								ti2 += 1
								hasnum = true
							} else {
								break
							}
						}
						if hasnum {
							if ti2 == len(txtu) || ti2 < len(txtu) && !unicode.IsLower(txtu[ti2]) {
								tseg = append(tseg, txtu[ti+1:ti2]...)
								wordsm[string(tseg)] += 1
								tseg = tseg[:0]
								ti = ti2
							}
						}
					}
				}
			} else {
				if preid != 3 {
					if len(tseg) > 0 {
						DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 3
				tseg = append(tseg, u)
			}
		}
		if len(tseg) > 0 {
			DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
		}
	}
	return words, wordsm
}

func DealCombiWord(tid int, tseg []rune, words []string, wordsm map[string]int, bEnLeterLowUpperSep bool) {
	switch tid {
	case 1:
		wordsm[string(tseg)] += 1
	case 2:
		//大写开头词，连续大写词分离，第一个是连续小写词分离
		i := 0
		baddwordd := false
	doagain:
		for i < len(tseg) && bEnLeterLowUpperSep {
			if i == 0 {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					wordsm[strings.ToLower(string(kk))] += 1
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						wordsm[strings.ToLower(string(kk[:len(kk)-1]))] += 1
						baddwordd = true
						i -= 1
					} else {
						wordsm[strings.ToLower(string(kk))] += 1
						baddwordd = true
					}
					goto doagain
				}
			} else {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					wordsm[strings.ToLower(string(kk))] += 1
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						wordsm[strings.ToLower(string(kk[:len(kk)-1]))] += 1
						baddwordd = true
						i -= 1
					} else {
						wordsm[strings.ToLower(string(kk))] += 1
						baddwordd = true
					}
					goto doagain
				}
			}
		}
		if baddwordd == false {
			if len(tseg) <= 256 {
				wordsm[strings.ToLower(string(tseg))] += 1
			} else {
				wordsm[strings.ToLower(string(tseg))[:256]] += 1
			}
		}
	case 3:
		cn := []byte(string(tseg))
		for len(cn) > 0 {
			mait := wordm.Prematch(cn)
			maitwds := []string{}
			for mait.Next() {
				maitwds = append(maitwds, s(mait.Key()))
			}
			if len(maitwds) > 0 {
				foundword := maitwds[rand.Intn(len(maitwds))]
				wordsm[foundword] += 1
				cn = cn[len(foundword):]
			} else {
				cnu := []rune(string(cn))
				//if IsChinese([]byte(string([]rune{cnu[0]}))) {
				wordsm[string([]rune{cnu[0]})] += 1
				//}
				cn = []byte(string(cnu[1:]))
			}
		}
	}
}

// OpenURL 用默认浏览器打开网址
func OpenURL(url string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "linux":
		cmd = "xdg-open"
		args = []string{url}
	}
	return exec.Command(cmd, args...).Start()
}

func httpUtilJs() {
	http.HandleFunc("/util.js", func(w http.ResponseWriter, r *http.Request) {
		w.Write(z(jsutil))
	})
}

func Rand[T Sortable](ls []T) {
	for i := 0; i < len(ls)/2; i += 1 {
		pos1 := rand.Intn(len(ls))
		pos2 := rand.Intn(len(ls))
		ls[pos1], ls[pos2] = ls[pos2], ls[pos1]
	}
}

func MemIndexDirHand(dir, port string) error {
	dir = distd(dir)
	idpath := make(map[uint32]string)
	dirname := dina(dir)
	if !(fie(dir + dirname + ".allfiles.flate")) {
		allfiles := []byte{}
		id := uint32(1)
		filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
			path = path[len(dir):]
			allfiles = append(allfiles, z(path)...)
			allfiles = append(allfiles, '\n')
			idpath[id] = path
			id += 1
			return nil
		})
		allfiles = enflate(allfiles, 9, nil)
		fiw(dir+dirname+".allfiles.flate", allfiles)
	} else {
		ctt := fir(dir + dirname + ".allfiles.flate")
		ctt = deflate(ctt, nil)
		lis := ssp(s(ctt), "\n")
		for i, li := range lis {
			li = strs(li)
			if li == "" {
				continue
			}
			idpath[uint32(i+1)] = li
		}
	}
	word_ids := make(map[string][]uint32)
	cnt := 0
	for i, li := range idpath {
		listr := strs(s(li))
		if listr != "" {
			_, wordsm := CutSentence(listr, false)
			for word, _ := range wordsm {
				ids, bids := word_ids[word]
				if bids {
					word_ids[word] = append(ids, uint32(i))
				} else {
					word_ids[word] = append(make([]uint32, 0, 8), uint32(i))
				}
			}
		}
		cnt += 1
		if cnt%10000 == 0 {
			dpr("idnex count", cnt)
		}
	}
	httpUtilJs()
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg")
		w.Write(z(svgs[34]))
	})
	http.HandleFunc("/open/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		//w.Header().Set("Content-Type", "application/octet-stream")
		//w.Header().Set("Content-Disposition", "attachment;filename=")
		//id := RequestGetParam(r, "id")
		//path, _ := idpath[su(id)]
		path := RequestGetParam(r, "path")
		log.Println("open path:", path)
		OpenWithDefault(dir + path)
	})
	http.HandleFunc("/down/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		//id := RequestGetParam(r, "id")
		//path, _ := idpath[su(id)]
		path := RequestGetParam(r, "path")
		w.Header().Set("Content-Disposition", "attachment;filename="+uden(fina(path)))
		log.Println("download path:", dir+path)
		Range := r.Header.Get("Range")
		if Range == "" {
			ff, ffe := os.OpenFile(dir+path, os.O_RDONLY, 0666)
			if ffe == nil {
				buf := make([]byte, 512*1024)
				endpos, _ := ff.Seek(0, os.SEEK_END)
				ff.Seek(0, os.SEEK_SET)
				w.Header().Set("Content-Range", "bytes 0-"+ds(endpos)+"/"+ds(endpos))
				w.Header().Set("Content-Length", ds(endpos))
				totalwcnt := int64(0)
				for i := int64(0); i < endpos; i += 512 * 1024 {
					rdn := int64(512 * 1024)
					if endpos-i < 512*1024 {
						rdn = endpos - i
					}
					rrdn, rdne := ff.Read(buf[:rdn])
					if rrdn > 0 {
						totalwcnt += int64(rrdn)
						w.Write(buf[:rrdn])
					}
					if rdne != nil {
						break
					}
				}
				ff.Close()
			}
		} else {
			log.Println("Range", Range)
			Range = Range[strings.Index(Range, "=")+1:]
			RangeLis := strings.Split(Range, "-")
			if len(RangeLis) == 2 {
				fmt.Println("RangeLis", RangeLis)
				RangeStart := sd(RangeLis[0])
				RangeEnd := sd(RangeLis[1])
				ff, ffe := os.OpenFile(dir+path, os.O_RDONLY, 0666)
				if ffe == nil {
					fmt.Println("open file ok")
					endpos, _ := ff.Seek(0, os.SEEK_END)
					ff.Seek(RangeStart, os.SEEK_SET)
					w.Header().Set("Content-Range", "bytes "+ds(RangeStart)+"-"+ds(RangeEnd)+"/"+ds(endpos))
					w.Header().Set("Content-Length", ds(RangeEnd-RangeStart))
					buf := make([]byte, 512*1024)
					totalw := int64(0)
					for i := RangeStart; i < RangeEnd; i += 512 * 1024 {
						rdn := int64(512 * 1024)
						if RangeEnd-RangeStart < 512*1024 {
							rdn = int64(RangeEnd - RangeStart)
						}
						rrdn, rdne := ff.Read(buf[:rdn])
						if rrdn > 0 {
							totalw += int64(rrdn)
							w.Write(buf[:rrdn])
						}
						if rdne != nil {
							break
						}
					}

					ff.Close()
				}
			}
		}
	})
	presearchname := ""
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		searchname := RequestGetParam(r, "q")
		if searchname != "" && searchname != presearchname {
			fia(dir+"search_history.txt", z(searchname+"\n"))
			presearchname = searchname
		}
		begin := sI(RequestGetParam(r, "begin"))
		randseed := sI(RequestGetParam(r, "rand"))
		if randseed != 0 {
			rand.Seed(d(randseed))
		}
		_, wordsm := CutSentence(searchname, false)
		idss := [][]uint32{}
		for word, _ := range wordsm {
			ids, bids := word_ids[word]
			if bids {
				idss = append(idss, ids)
			}
		}
		ids := intersect[uint32](u4cmp, idss...)
		qs[uint32](u4cmp, ids)
		if randseed != 0 {
			Rand[uint32](ids)
		}
		dpr("searchname", searchname, "begin", begin, "ids", len(ids), "wordsm", wordsm, "RequestURI", r.RequestURI)
		booklist := ""
		cnt := 0
		pagecnt := 1024
		bsetpagejump := false
		for _, id := range ids {
			cnt += 1
			if cnt > begin {
				//dpr("id", id)
				pa, bpa := idpath[id]
				if bpa {
					booklist += "<div>[<a download target='_blank' href=\"/down/?path=" + pa + "\" >下载</a>]<a download href=\"/open/?path=" + pa + "\" >" + pa + "</a></div>"
				}
				if cnt-begin >= pagecnt {
					booklist += "<div>"
					if cnt-2*pagecnt >= 0 {
						booklist += "<a href=\"/?q=" + searchname + "&begin=" + Is(cnt-2*pagecnt) + "&rand=" + Is(randseed) + "\" >上一页</a>&nbsp;&nbsp;"
					}
					booklist += "<a href=\"/?q=" + searchname + "&begin=" + Is(cnt) + "&rand=" + Is(randseed) + "\" >下一页</a></div>"
					bsetpagejump = true
					break
				}
			}
		}
		if bsetpagejump == false && cnt > pagecnt {
			booklist += "<div>"
			booklist += "<a href=\"/?q=" + searchname + "&begin=" + Is(begin-pagecnt) + "&rand=" + Is(randseed) + "\" >上一页</a>&nbsp;&nbsp;"
		}
		recentlist := ""
		ctt := fir(dir + "search_history.txt")
		searchis := ssp(s(ctt), "\n")
		hism := make(map[string]bool)
		for i := len(searchis) - 1; i >= 0; i -= 1 {
			_, be := hism[searchis[i]]
			if be == false {
				hism[searchis[i]] = true
				recentlist += "<a href='/?q=" + searchis[i] + "&rand=" + ds(time.Now().Unix()) + "'>" + searchis[i] + "</a>&nbsp;&nbsp;"
			}
		}
		html := `<html>
<head>
<title>文件搜索结果</title>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1.0" />
<style>
</style>
<script src='/util.js' type='text/javascript'></script>
</head>
<body>
<h1 style='font-color:blue;'>文件搜索结果</h1>
<form action="/" method="get">
<div>共有文件` + Is(len(idpath)) + `</div>
<input type="text" value="` + searchname + `" name="q" placeholder="关键词" style='font-size:18pt;height:30pt;width:300pt;' ><br>
<input type="hidden" value="0" name="begin">
<input type="hidden" value="` + ds(time.Now().Unix()) + `" name="rand">
<input type="submit" value="搜索" style="font-size:25pt;height:30pt;">
</form>
<br/>
<div>最近:` + recentlist + `</div>
<div>` + booklist + `</div>
</body></html>`
		w.Write([]byte(html))
	})
	return nil
}

func MemIndexDirHttp(dir, port string) error {
	MemIndexDirHand(dir, port)
	go func() {
		time.Sleep(1 * time.Second)
		OpenURL("http://127.0.0.1:" + port)
	}()
	s := &http.Server{
		Addr: ":" + port,
		//Handler:        &MyHandler{},
		ReadTimeout:    60 * time.Second,
		WriteTimeout:   7 * 24 * 3600 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	pr("http server start:" + "http://127.0.0.1:" + port)
	log.Fatal(s.ListenAndServe())
	return nil
}

func MemIndexDirHttps(dir, port string) (er error) {
	MemIndexDirHand(dir, port)
	go func() {
		time.Sleep(1 * time.Second)
		OpenURL("https://127.0.0.1:" + port)
	}()
	s := &http.Server{
		Addr: ":" + port,
		//Handler:        &MyHandler{},
		ReadTimeout:    3600 * time.Second,
		WriteTimeout:   3600 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	pr("https server start:" + "https://127.0.0.1:" + port)
	if fie("httpscer") == false {
		fiw("httpscer", httpscer)
	}
	if fie("httpskey") == false {
		fiw("httpskey", httpskey)
	}
	log.Fatal(s.ListenAndServeTLS(`httpscer`, `httpskey`))
	return er
}

// OpenWithDefault 用系统默认程序打开文件/文件夹
func OpenWithDefault(path string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		// Windows: start 命令
		cmd = exec.Command("cmd", "/c", "start", "", path)
	case "darwin":
		// macOS: open 命令
		cmd = exec.Command("open", path)
	case "linux":
		// Linux: xdg-open
		cmd = exec.Command("xdg-open", path)
	default:
		return os.ErrInvalid
	}

	cmd.Stderr = nil // 不弹黑窗
	return cmd.Start()
}

func pasep() string {
	return "/"
}
func paossep() string {
	switch runtime.GOOS {
	case "windows":
		return "\\"
	default:
		return "/"
	}
}

// path to os path
func paos(path string) string {
	return regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, paossep())
}

// file copy to file path
func ficp(src, target string) (er error) {
	src = fistd(src)
	target = fistd(target)
	if src == target {
		return e("source target are same:", src)
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	//dpr(oldrmpushf, oldrmpushferr, src)
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		if sli(target, "/") != -1 {
			targetdir := target[:sli(target, "/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := padi(target)
		os.MkdirAll(tarfdir, 0666)
		compactrmpushf, compactrmpushfe := os.OpenFile(target+".wutemp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		//dpr(compactrmpushf, compactrmpushfe, target+".wutemp")
		if compactrmpushfe != nil {
			return compactrmpushfe
		}
		endpos, seeke0 := oldrmpushf.Seek(0, os.SEEK_END)
		if seeke0 != nil {
			return seeke0
		}
		if endpos > 0 {
			readbuf := make([]byte, 256*1024)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				n, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					compactrmpushf.Close()
					oldrmpushf.Close()
					os.Remove(target + ".wutemp")
					return readerr
				}
				_, we := compactrmpushf.Write(readbuf[:n])
				if we != nil {
					dpr("Write target error", target)
					return we
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 30 {
					startt = time.Now()
					fmt.Println("FileCopy", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			chte := os.Chtimes(target+".wutemp", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			if chte != nil {
				er = chte
			}
		}
		cle := compactrmpushf.Close()
		if cle != nil {
			er = cle
		}
		rene := os.Rename(target+".wutemp", target)
		if rene != nil {
			er = rene
		}
		return er
	} else {
		return oldrmpushferr
	}
}

// file move to file path
func fimv(src, target string) (er error) {
	src = fistd(src)
	target = fistd(target)
	if src == target {
		return e("source target are same", src, target)
	}
	ore := os.Rename(src, target)
	if ore == nil {
		return nil
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	//dpr(oldrmpushf, oldrmpushferr, src)
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		if sli(target, "/") != -1 {
			targetdir := target[:sli(target, "/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := padi(target)
		os.MkdirAll(tarfdir, 0666)
		compactrmpushf, compactrmpushfe := os.OpenFile(target+".wutemp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		dpr(compactrmpushf, compactrmpushfe, target+".wutemp")
		if compactrmpushfe != nil {
			return compactrmpushfe
		}
		endpos, seeke0 := oldrmpushf.Seek(0, os.SEEK_END)
		if seeke0 != nil {
			return seeke0
		}
		if endpos > 0 {
			readbuf := make([]byte, 256*1024)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				n, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					compactrmpushf.Close()
					oldrmpushf.Close()
					os.Remove(target + ".wutemp")
					return readerr
				}
				_, we := compactrmpushf.Write(readbuf[:n])
				if we != nil {
					dpr("Write target error", target)
					return we
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 30 {
					startt = time.Now()
					fmt.Println("FileCopy", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			chte := os.Chtimes(target+".wutemp", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			if chte != nil {
				er = chte
			}
		}
		cle := compactrmpushf.Close()
		if cle != nil {
			er = cle
		}
		rene := os.Rename(target+".wutemp", target)
		if rene != nil {
			er = rene
		}
		if er == nil {
			os.Remove(src)
		}
		return er
	} else {
		return oldrmpushferr
	}
}

func ssi(ss []string, s string) (i int) {
	for _, v := range ss {
		if v == s {
			return i
		}
	}
	return -1
}

func disearch(srcroot, curssrcdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, rt *time.Time, nowcnt, cntfound *int, pathregexre, path_exclude_re, namere, contentregexre *regexp.Regexp, ffs *[]string, fssize *[]int64, fsmodtime *[]int64, bfindfile, bfindfolder bool, curdeep, maxdeep int64, bprint_found_path bool) {
	curdeep += 1
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil || dinfo == nil {
				fmt.Println(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				//fmt.Println("Search Dir", *cntfound, *nowcnt, curssrcdir, dinfo.Name())
			}
			if subfi.IsDir() {
				*nowcnt += 1
				bfoundd := false
				if bfindfolder && dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
					srcfp := curssrcdir + subfi.Name() + "/"
					bpathpass := false
					if pathregexre != nil && pathregexre.MatchString(srcfp) {
						bpathpass = true
					}
					if bpathpass == false && namere != nil {
						if namere.MatchString(subfi.Name()) {
							bpathpass = true
						} else {
							bpathpass = false
						}
					}
					if bpathpass == false && namere == nil && pathregexre == nil {
						bpathpass = true
					}
					if bpathpass == true && path_exclude_re != nil {
						if path_exclude_re.MatchString(srcfp) {
							bpathpass = false
						}
					}
					if bpathpass {
						bfoundd = true
						stdpa := pastd(srcfp + PS)
						if bprint_found_path {
							dpr(stdpa)
						}
						if ffs != nil {
							*ffs = append(*ffs, stdpa)
							fst := fistat(stdpa)
							if fssize != nil {
								*fssize = append(*fssize, fst.Size())
							}
							if fsmodtime != nil {
								*fsmodtime = append(*fsmodtime, fst.ModTime().Unix())
							}
						}
						*cntfound += 1
					}
				}
				if bfoundd == false && curdeep < maxdeep {
					disearch(srcroot, curssrcdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, rt, nowcnt, cntfound, pathregexre, path_exclude_re, namere, contentregexre, ffs, fssize, fsmodtime, bfindfile, bfindfolder, curdeep, maxdeep, bprint_found_path)
				}
			} else {
				*nowcnt += 1
				if bfindfile && dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
					srcfp := curssrcdir + subfi.Name()
					bpathpass := false
					if pathregexre != nil && pathregexre.MatchString(srcfp) {
						bpathpass = true
					}
					if bpathpass == false && namere != nil {
						if namere.MatchString(subfi.Name()) {
							bpathpass = true
						} else {
							bpathpass = false
						}
					}
					if bpathpass == false && namere == nil && pathregexre == nil {
						bpathpass = true
					}
					if bpathpass == true && path_exclude_re != nil {
						if path_exclude_re.MatchString(srcfp) {
							bpathpass = false
						}
					}
					if bpathpass {
						if contentregexre == nil {
							stdpa := pastd(srcfp)
							if bprint_found_path {
								dpr(stdpa)
							}
							if ffs != nil {
								*ffs = append(*ffs, pastd(stdpa))
								fst := fistat(stdpa)
								if fssize != nil {
									*fssize = append(*fssize, fst.Size())
								}
								if fsmodtime != nil {
									*fsmodtime = append(*fsmodtime, fst.ModTime().Unix())
								}
							}
							*cntfound += 1
						} else {
							disearchCheckFileContent(srcfp, contentregexre, ffs, fssize, fsmodtime, cntfound, bprint_found_path)
						}
					}
				}
			}
		}
	}
}
func disearchCheckFileContent(src string, ttre *regexp.Regexp, ffs *[]string, fssize *[]int64, fsmodtime *[]int64, cntfound *int, bprint_found_path bool) bool {
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	if oldrmpushferr == nil {
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		if endpos > 0 {
			oldrmpushf.Seek(0, os.SEEK_SET)
			readbuf := make([]byte, 1024*1024)
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				_, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					oldrmpushf.Close()
					return false
				}
				if len(ttre.FindAllSubmatchIndex(readbuf[:readlen], 1)) > 0 {
					stdpa := pastd(src)
					if bprint_found_path {
						dpr(stdpa)
					}
					if ffs != nil {
						*ffs = append(*ffs, stdpa)
						fst, _ := oldrmpushf.Stat()
						if fssize != nil {
							*fssize = append(*fssize, fst.Size())
						}
						if fsmodtime != nil {
							*fsmodtime = append(*fsmodtime, fst.ModTime().Unix())
						}
					}
					*cntfound += 1
					return true
				}
			}
			oldrmpushf.Close()
			return false
		}
		oldrmpushf.Close()
		return false
	} else {
		return false
	}
}

// copy dir
func dicp(srcroot, tarroot string) error {
	return dicpi(srcroot, srcroot, tarroot, tzero(), tmax(), 0, dma, nil, nil, nil, nil)
}

// copy dir with filter;
func dicpi(srcroot, curssrcdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, dealfilecnt, foundcnt *int, pathregexre, contentregexre *regexp.Regexp) (er error) {
	srcroot = distd(srcroot)
	curssrcdir = distd(curssrcdir)
	tarroot = distd(tarroot)
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse != nil {
		wpr("os.ReadDir error", subse)
		er = subse
	}
	for _, subfi := range srcsubs {
		if subfi.Name() == "." || subfi.Name() == ".." {
			continue
		}
		dinfo, dinfoe := subfi.Info()
		if dinfoe != nil {
			dpr(dinfoe)
			continue
		}
		if subfi.IsDir() {
			er2 := dicpi(srcroot, curssrcdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, dealfilecnt, foundcnt, pathregexre, contentregexre)
			if er2 != nil {
				er = er
			}
		} else {
			if dealfilecnt != nil {
				*dealfilecnt += 1
			}
			if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
				srcfp := curssrcdir + subfi.Name()
				if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
					if contentregexre == nil {
						tarfp := tarroot + srcfp[len(srcroot):]
						er2 := ficp(srcfp, tarfp)
						if er2 != nil {
							er = er2
						}
						if foundcnt != nil {
							*foundcnt += 1
						}
					} else {
						tarfp := tarroot + srcfp[len(srcroot):]
						er2 := ficpctrx(srcfp, tarfp, contentregexre)
						if er2 != nil {
							er = er2
						}
						if foundcnt != nil {
							*foundcnt += 1
						}
					}
				}
			}
		}
	}
	return er
}

// dir move to dir path
func dimv(dirsrc, dirtar string) error {
	dirsrc = distd(dirsrc)
	dirtar = distd(dirtar)
	re := os.Rename(dirsrc, dirtar)
	if re == nil {
		return nil
	}
	if die(dirtar) {
		return re
	}
	if dirsrc == dirtar {
		return nil
	}
	dicpe := dicp(dirsrc, dirtar)
	if dicpe == nil {
		return os.RemoveAll(dirsrc)
	} else {
		return dicpe
	}
}

// dir move inner
func dimvi(srcroot, curssrcdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, rt *time.Time, nowcnt, cntfound *int, pathregexre, contentregexre *regexp.Regexp) (er error) {
	srcroot = distd(srcroot)
	curssrcdir = distd(curssrcdir)
	tarroot = distd(tarroot)
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse != nil {
		er = subse
	}
	for _, subfi := range srcsubs {
		if subfi.Name() == "." || subfi.Name() == ".." {
			continue
		}
		dinfo, dinfoe := subfi.Info()
		if dinfoe != nil {
			dpr(dinfoe)
			er = dinfoe
			continue
		}
		if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
			*rt = time.Now()
			//fmt.Println("Search Dir", *cntfound, *nowcnt, curssrcdir, dinfo.Name())
		}
		if subfi.IsDir() {
			er2 := dimvi(srcroot, curssrcdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, rt, nowcnt, cntfound, pathregexre, contentregexre)
			if er2 != nil {
				er = er2
			}
		} else {
			*nowcnt += 1
			if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
				srcfp := curssrcdir + subfi.Name()
				if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
					if contentregexre == nil {
						tarfp := tarroot + srcfp[len(srcroot):]
						if os.Rename(srcfp, tarfp) != nil {
							er2 := fimv(srcfp, tarfp)
							if er2 != nil {
								er = er2
							}
						}
						*cntfound += 1
					} else {
						tarfp := tarroot + srcfp[len(srcroot):]
						er2 := fimvctrx(srcfp, tarfp, contentregexre)
						if er2 != nil {
							er = er2
						}
						*cntfound += 1
					}
				}
			}
		}
	}
	return er
}

// file copy with pre content=ct regex test
func ficpctrx(src, target string, precttrx *regexp.Regexp) error {
	if src == target {
		return e("source target are same", src, target)
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		targetdir := ""
		if strings.IndexAny(target, "\\/") != -1 {
			targetdir = target[:strings.IndexAny(target, "\\/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := targetdir
		os.MkdirAll(tarfdir, 0666)
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		var compactrmpushf *os.File
		if endpos > 0 {
			readbuf := make([]byte, 25*1024)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			pass := false
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				_, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					oldrmpushf.Close()
					os.Remove(target + ".wutemp")
					return e("读取文件数据失败", readerr)
				}
				if pass == false {
					if len(precttrx.FindAllSubmatchIndex(readbuf[:readlen], 1)) > 0 {
						var compactrmpushfe error
						compactrmpushf, compactrmpushfe = os.OpenFile(target+".wutemp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
						if compactrmpushfe != nil {
							return e("Open target file for write error", compactrmpushfe)
						}
						pass = true
					} else {
						return e("文件头部没有匹配正则表达式")
					}
				}
				_, we := compactrmpushf.Write(readbuf[:readlen])
				if we != nil {
					compactrmpushf.Close()
					return e("Write target error", target)
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 8 {
					startt = time.Now()
					fmt.Println("ficpctrx", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		if compactrmpushf != nil {
			compactrmpushf.Close()
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			er := os.Chtimes(target+".wutemp", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			if er != nil {
				wpr("修改文件时间失败", target+".wutemp")
			}
		}
		os.Rename(target+".wutemp", target)
		return nil
	} else {
		return e("源文件没有打开")
	}
}

// file move content regex
func fimvctrx(src, target string, ttre *regexp.Regexp) (er error) {
	src = fistd(src)
	target = fistd(src)
	if src == target {
		return e("source target are same", src)
	}
	osre := os.Rename(src, target)
	if osre == nil {
		return nil
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		targetdir := ""
		if strings.IndexAny(target, "\\/") != -1 {
			targetdir = target[:strings.IndexAny(target, "\\/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := targetdir
		os.MkdirAll(tarfdir, 0666)
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		var compactrmpushf *os.File
		if endpos > 0 {
			readbuf := make([]byte, 256*1024)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			pass := false
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				_, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					os.Remove(target + ".wutemp")
					return readerr
				}
				if pass == false {
					if len(ttre.FindAllSubmatchIndex(readbuf[:readlen], 1)) > 0 {
						var compactrmpushfe error
						compactrmpushf, compactrmpushfe = os.OpenFile(target+".wutemp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
						if compactrmpushfe != nil {
							dpr("Open target file for write error", target)
							return compactrmpushfe
						}
						pass = true
					} else {
						return e("content do not match error")
					}
				}
				_, we := compactrmpushf.Write(readbuf[:readlen])
				if we != nil {
					dpr("Write target error", target)
					compactrmpushf.Close()
					return we
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 8 {
					startt = time.Now()
					fmt.Println("fimvctrx", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		if compactrmpushf != nil {
			compactrmpushf.Close()
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			chte := os.Chtimes(target+".wutemp", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			if chte != nil {
				er = chte
			}
		}
		ore := os.Rename(target+".wutemp", target)
		if ore != nil {
			er = ore
		}
		return er
	} else {
		return oldrmpushferr
	}
}

func lktar(linkpath string) string {
	tar, _ := os.Readlink(linkpath)
	return tar
}

// string split any char in sep
func sspa(src, sep string) (out []string) {
	p := 0
	for {
		i := strings.IndexAny(src[p:], sep)
		if i == -1 {
			out = append(out, src[p:])
			break
		}
		out = append(out, src[p:p+i])
		p = p + i + 1
	}
	return out
}

// bytes 1 byte bigendian to integer
func z1be[T Integer](buf []byte) (out T) {
	return T(buf[0])
}

// bytes 2 byte bigendian to Integer
func z2be[T Integer](buf []byte) (out T) {
	return T(binary.BigEndian.Uint16(buf))
}

// bytes 3 byte bigendian to Integer
func z3be[T Integer](buf []byte) (out T) {
	bu := make([]byte, 4)
	bu[0], bu[1], bu[2] = buf[0], buf[1], buf[2]
	return T(binary.BigEndian.Uint32(bu))
}

// bytes 4 byte bigendian to Integer
func z4be[T Integer](buf []byte) (out T) {
	return T(binary.BigEndian.Uint32(buf))
}

// bytes 5 byte bigendian to Integer
func z5be[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[0], bu[1], bu[2], bu[3], bu[4] = buf[0], buf[1], buf[2], buf[3], buf[4]
	return T(binary.BigEndian.Uint64(bu))
}

// bytes 6 byte bigendian to Integer
func z6be[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[0], bu[1], bu[2], bu[3], bu[4], bu[5] = buf[0], buf[1], buf[2], buf[3], buf[4], buf[5]
	return T(binary.BigEndian.Uint64(bu))
}

// bytes 7 byte bigendian to Integer
func z7be[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[0], bu[1], bu[2], bu[3], bu[4], bu[5], bu[6] = buf[0], buf[1], buf[2], buf[3], buf[4], buf[5], buf[6]
	return T(binary.BigEndian.Uint64(bu))
}

// bytes 8 byte bigendian to Integer
func z8be[T Integer](buf []byte) (out T) {
	return T(binary.BigEndian.Uint64(buf))
}

// bytes 1 byte bigendian to integer
func z1le[T Integer](buf []byte) (out T) {
	return T(buf[0])
}

// bytes 2 byte bigendian to Integer
func z2le[T Integer](buf []byte) (out T) {
	return T(binary.LittleEndian.Uint16(buf))
}

// bytes 3 byte bigendian to Integer
func z3le[T Integer](buf []byte) (out T) {
	bu := make([]byte, 4)
	bu[2], bu[1], bu[0] = buf[0], buf[1], buf[2]
	return T(binary.LittleEndian.Uint32(bu))
}

// bytes 4 byte bigendian to Integer
func z4le[T Integer](buf []byte) (out T) {
	return T(binary.LittleEndian.Uint32(buf))
}

// bytes 5 byte bigendian to Integer
func z5le[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[4], bu[3], bu[2], bu[1], bu[0] = buf[0], buf[1], buf[2], buf[3], buf[4]
	return T(binary.LittleEndian.Uint64(bu))
}

// bytes 6 byte bigendian to Integer
func z6le[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[5], bu[4], bu[3], bu[2], bu[1], bu[0] = buf[0], buf[1], buf[2], buf[3], buf[4], buf[5]
	return T(binary.LittleEndian.Uint64(bu))
}

// bytes 7 byte bigendian to Integer
func z7le[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[7], bu[5], bu[4], bu[3], bu[2], bu[1], bu[0] = buf[0], buf[1], buf[2], buf[3], buf[4], buf[5], buf[6]
	return T(binary.LittleEndian.Uint64(bu))
}

// bytes 8 byte bigendian to Integer
func z8le[T Integer](buf []byte) (out T) {
	return T(binary.LittleEndian.Uint64(buf))
}

func zcombi(as ...any) (bs []byte) {
	for _, a := range as {
		switch v := a.(type) {
		case int:
			bs = append(bs, Iz(v)...)
		case int8:
			bs = append(bs, ddz(v)...)
		case int16:
			bs = append(bs, d2z(v)...)
		case int32:
			bs = append(bs, d4z(v)...)
		case int64:
			bs = append(bs, dz(v)...)
		case uint:
			bs = append(bs, Uz(v)...)
		case uint8:
			bs = append(bs, v)
		case uint16:
			bs = append(bs, u2z(v)...)
		case uint32:
			bs = append(bs, u4z(v)...)
		case uint64:
			bs = append(bs, uz(v)...)
		case float32:
			bs = append(bs, f4z(v)...)
		case float64:
			bs = append(bs, fz(v)...)
		case bool:
			if v {
				bs = append(bs, '1')
			} else {
				bs = append(bs, '0')
			}
		case []byte:
			bs = append(bs, v...)
		case string:
			bs = append(bs, z(v)...)
		case [][]byte:
			bs = append(bs, bytes.Join(v, []byte{})...)
		default:
			E("unsupport type", tn(a))
		}
	}
	return bs
}

func zjoin(va [][]byte, sep any) (out []byte) {
	switch se := sep.(type) {
	case byte:
		return bytes.Join(va, []byte{se})
	case rune:
		return bytes.Join(va, z(string([]rune{se})))
	case []byte:
		return bytes.Join(va, se)
	default:
		E("bytes join seporate type error", tn(se), se)
	}
	return out
}

// type to id
func tid(a any) int {
	switch a.(type) {
	case int:
		return 1
	case int8:
		return 2
	case int16:
		return 3
	case int32:
		return 4
	case int64:
		return 5
	case uint:
		return 6
	case uint8:
		return 7
	case uint16:
		return 8
	case uint32:
		return 9
	case uint64:
		return 10
	case float32:
		return 11
	case float64:
		return 12
	case bool:
		return 13
	case string:
		return 14
	case []int:
		return 15
	case []int8:
		return 16
	case []int16:
		return 17
	case []int32:
		return 18
	case []int64:
		return 19
	case []uint:
		return 20
	case []uint8:
		return 21
	case []uint16:
		return 22
	case []uint32:
		return 23
	case []uint64:
		return 24
	case []float32:
		return 25
	case []float64:
		return 26
	case []bool:
		return 27
	case []string:
		return 28
	default:
		E("unsupport type", tn(a))
	}
	return -1
}

// pointer address to uint64
func poiu(v interface{}) uint64 {
	switch v.(type) {
	case *int:
		s4s := fmt.Sprintf("%p", v.(*int))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *int8:
		s4s := fmt.Sprintf("%p", v.(*int8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *int16:
		s4s := fmt.Sprintf("%p", v.(*int16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *int32:
		s4s := fmt.Sprintf("%p", v.(*int32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *int64:
		s4s := fmt.Sprintf("%p", v.(*int64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint:
		s4s := fmt.Sprintf("%p", v.(*uint))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint8:
		s4s := fmt.Sprintf("%p", v.(*uint8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint16:
		s4s := fmt.Sprintf("%p", v.(*uint16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint32:
		s4s := fmt.Sprintf("%p", v.(*uint32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint64:
		s4s := fmt.Sprintf("%p", v.(*uint64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *float32:
		s4s := fmt.Sprintf("%p", v.(*float32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *float64:
		s4s := fmt.Sprintf("%p", v.(*float64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *bool:
		s4s := fmt.Sprintf("%p", v.(*bool))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *string:
		s4s := fmt.Sprintf("%p", v.(*string))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int:
		s4s := fmt.Sprintf("%p", v.([]int))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int8:
		s4s := fmt.Sprintf("%p", v.([]int8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int16:
		s4s := fmt.Sprintf("%p", v.([]int16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int32:
		s4s := fmt.Sprintf("%p", v.([]int32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int64:
		s4s := fmt.Sprintf("%p", v.([]int64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint:
		s4s := fmt.Sprintf("%p", v.([]uint))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint8:
		s4s := fmt.Sprintf("%p", v.([]uint8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint16:
		s4s := fmt.Sprintf("%p", v.([]uint16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint32:
		s4s := fmt.Sprintf("%p", v.([]uint32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint64:
		s4s := fmt.Sprintf("%p", v.([]uint64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []float32:
		s4s := fmt.Sprintf("%p", v.([]float32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []float64:
		s4s := fmt.Sprintf("%p", v.([]float64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []bool:
		s4s := fmt.Sprintf("%p", v.([]bool))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []string:
		s4s := fmt.Sprintf("%p", v.([]string))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int:
		s4s := fmt.Sprintf("%p", v.([][]int))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int8:
		s4s := fmt.Sprintf("%p", v.([][]int8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int16:
		s4s := fmt.Sprintf("%p", v.([][]int16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int32:
		s4s := fmt.Sprintf("%p", v.([][]int32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int64:
		s4s := fmt.Sprintf("%p", v.([][]int64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint:
		s4s := fmt.Sprintf("%p", v.([][]uint))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint8:
		s4s := fmt.Sprintf("%p", v.([][]uint8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint16:
		s4s := fmt.Sprintf("%p", v.([][]uint16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint32:
		s4s := fmt.Sprintf("%p", v.([][]uint32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint64:
		s4s := fmt.Sprintf("%p", v.([][]uint64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]float32:
		s4s := fmt.Sprintf("%p", v.([][]float32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]float64:
		s4s := fmt.Sprintf("%p", v.([][]float64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]bool:
		s4s := fmt.Sprintf("%p", v.([][]bool))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]string:
		s4s := fmt.Sprintf("%p", v.([][]string))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	default:
		panic("unknow type:" + reflect.TypeOf(v).Name())
	}
	return 0
}

type slicepool struct {
	mu   *sync.Mutex
	pool map[int]*sync.Pool
	size int64
	//errorrcd map[int]string
}

var slicepools sync.Map //=make(map[int]any) //any==slicepool //map[int]*sync.Pool

func smfree[T any](buf []T) {
	if cap(buf) == 0 {
		return
	}
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	pool, b := tp.(*slicepool).pool[I(cap(buf))]
	if b == false {
		tp.(*slicepool).pool[I(cap(buf))] = &sync.Pool{
			New: func() interface{} {
				return make([]int32, cap(buf))
			},
		}
		pool, _ = tp.(*slicepool).pool[I(cap(buf))]
	}
	// oldstack, be := tp.(*slicepool).errorrcd[poiu(buf)]
	// if be == false {
	// 	tp.(*slicepool).errorrcd[poiu(buf)] = FileI4pack(5)
	// } else {
	// 	panic("pool have error",tn(a))
	// }
	pool.Put(buf[:cap(buf)])
	tp.(*slicepool).size -= d(cap(buf) * I(unsafe.Sizeof([1]T{})))
	tp.(*slicepool).mu.Unlock()
}

func smmake[T any](siz int) []T {
	size := Istep(siz, 512)
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	pool, b := tp.(*slicepool).pool[size]
	if b == false {
		tp.(*slicepool).pool[size] = &sync.Pool{
			New: func() interface{} {
				return make([]T, size)
			},
		}
		pool, _ = tp.(*slicepool).pool[size]
	}
	buf := pool.Get().([]T)
	//delete(tp.(*slicepool), poiu(buf))
	tp.(*slicepool).size += d(cap(buf) * I(unsafe.Sizeof([1]T{})))
	tp.(*slicepool).mu.Unlock()
	buf = buf[:siz]
	return buf
}

// slice memory make by init size;
func smmakeinit[T any](siz, inisiz int) []T {
	size := Istep(siz, 512)
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	pool, b := tp.(*slicepool).pool[size]
	if b == false {
		tp.(*slicepool).pool[size] = &sync.Pool{
			New: func() interface{} {
				return make([]T, size)
			},
		}
		pool, _ = tp.(*slicepool).pool[size]
	}
	buf := pool.Get().([]T)
	//delete(tp.(*slicepool), poiu(buf))
	tp.(*slicepool).size += d(cap(buf) * I(unsafe.Sizeof([1]T{})))
	tp.(*slicepool).mu.Unlock()
	if inisiz >= 0 {
		for i := 0; i < inisiz; i += 1 {
			buf[i] = a
		}
		return buf[:inisiz]
	} else {
		return buf[:siz]
	}
}

// slice memory make by step;
func smmakestep[T any](siz, step int) []T {
	var size int = siz
	if siz%step != 0 {
		size += step - siz%step
	}
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	pool, b := tp.(*slicepool).pool[size]
	if b == false {
		tp.(*slicepool).pool[size] = &sync.Pool{
			New: func() interface{} {
				return make([]T, size)
			},
		}
		pool, _ = tp.(*slicepool).pool[size]
	}
	buf := pool.Get().([]T)
	//delete(tp.(*slicepool)., poiu(buf))
	tp.(*slicepool).size += d(cap(buf) * I(unsafe.Sizeof([1]T{})))
	tp.(*slicepool).mu.Unlock()
	buf = buf[:siz]
	return buf
}

// slice memory using size;
func smusing[T any]() (usingmem int64) {
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	usingms := tp.(*slicepool).size
	tp.(*slicepool).mu.Unlock()
	return usingms
}

// 排列求值
func pm(n, m int) int {
	rl := float64(1)
	for i := n; i > n-m; i-- {
		fmt.Println("i0", i)
		rl *= float64(i)
	}
	return int(rl)
}

// 组合求值
func cb(n, m int) int {
	rl := float64(1)
	for i := n; i > n-m; i-- {
		rl *= float64(i)
	}
	for i := m; i > 1; i-- {
		rl /= float64(i)
	}
	return int(rl)
}

// permutation items do func
func pmdo[T any](do func(vals ...T) error, n int, vals ...T) error {
	if n <= 0 || len(vals) == 0 || n > len(vals) {
		return e("permutation number or values length less than number error", n)
	}
	curis := make([]int, n)
	for {
		curvals := []T{}
		for _, i := range curis {
			curvals = append(curvals, vals[i])
		}
		er := do(curvals...)
		if er != nil {
			return er
		}
		//curis 总是最后一个加1, 满len(vals)向前进位
		if curis[len(curis)-1]+1 < len(vals) {
			curis[len(curis)-1] += 1
		} else {
			bfull := true
			for i := len(curis) - 1; i >= 0; i -= 1 {
				if curis[i]+1 == len(vals) {
					curis[i] = 0
				} else {
					curis[i] += 1
					bfull = false
					break
				}
			}
			if bfull {
				break
			}
		}
	}
	return nil
}

// permutation 2 dimension items do func
func pm2ddo[T any](do func(vals ...T) error, n int, vals ...[]T) error {
	if n <= 0 || len(vals) == 0 || n > len(vals) {
		return e("permutation number or values length less than number error", n)
	}
	curis := make([]int, n)
	for {
		curvals := []T{}
		for j, i := range curis {
			curvals = append(curvals, vals[j][i])
		}
		er := do(curvals...)
		if er != nil {
			return er
		}
		//curis 总是最后一个加1, 满len(vals)向前进位
		if curis[len(curis)-1]+1 < len(vals[len(vals)-1]) {
			curis[len(curis)-1] += 1
		} else {
			bfull := true
			for i := len(curis) - 1; i >= 0; i -= 1 {
				if curis[i]+1 == len(vals[i]) {
					curis[i] = 0
				} else {
					curis[i] += 1
					bfull = false
					break
				}
			}
			if bfull {
				break
			}
		}
	}
	return nil
}

// combination items do func
func cbdo[T any](do func(vals ...T) error, n int, vals ...T) error {
	if n <= 0 || len(vals) == 0 || n > len(vals) {
		return e("permutation number or values length less than number error", n)
	}
	curis := make([]int, n)
	for i := 0; i < n; i += 1 {
		curis[i] = i
	}
	for {
		curvals := []T{}
		for _, i := range curis {
			curvals = append(curvals, vals[i])
		}
		er := do(curvals...)
		if er != nil {
			return er
		}
		//curis 总是最后一个加1, 满len(vals)向前进位
		ballfull := false
		for {
			bfull := true
			if curis[len(curis)-1]+1 < len(vals) {
				curis[len(curis)-1] += 1
			} else {
				for i := len(curis) - 1; i >= 0; i -= 1 {
					if curis[i]+1 == len(vals) {
						curis[i] = 0
					} else {
						curis[i] += 1
						bfull = false
						break
					}
				}
			}
			if bfull {
				ballfull = true
				break
			}
			haverepeat := false
			for i := 0; i < n; i += 1 {
				for j := 0; j < n; j += 1 {
					if i != j && curis[i] == curis[j] {
						haverepeat = true
						break
					}
				}
			}
			if haverepeat == false {
				break
			}
		}
		if ballfull {
			break
		}
	}
	return nil
}

// combination 2 dimension items do func
func cb2ddo[T any](do func(vals ...T) error, n int, vals ...[]T) error {
	if n <= 0 || len(vals) == 0 || n > len(vals) {
		return e("permutation number or values length less than number error", n)
	}
	curis := make([]int, n)
	for {
		curvals := []T{}
		for j, i := range curis {
			curvals = append(curvals, vals[j][i])
		}
		er := do(curvals...)
		if er != nil {
			return er
		}
		//curis 总是最后一个加1, 满len(vals)向前进位
		ballfull := false
		for {
			bfull := true
			if curis[len(curis)-1]+1 < len(vals[len(vals)-1]) {
				curis[len(curis)-1] += 1
			} else {
				for i := len(curis) - 1; i >= 0; i -= 1 {
					if curis[i]+1 == len(vals[i]) {
						curis[i] = 0
					} else {
						curis[i] += 1
						bfull = false
						break
					}
				}
			}
			if bfull {
				ballfull = true
				break
			}
			haverepeat := false
			for i := 0; i < n; i += 1 {
				for j := 0; j < n; j += 1 {
					if i != j && curis[i] == curis[j] {
						haverepeat = true
						break
					}
				}
			}
			if haverepeat == false {
				break
			}
		}
		if ballfull {
			break
		}
	}
	return nil
}

func Ibis(v I) string {
	return fmt.Sprintf("%b", v)
}
func Ubis(v U) string {
	return fmt.Sprintf("%b", v)
}
func dbis(v d) string {
	return fmt.Sprintf("%b", v)
}
func ubis(v u) string {
	return fmt.Sprintf("%b", v)
}

func Ibims(v I) string {
	out := []byte{}
	for i := 63; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}
func Ubims(v U) string {
	out := []byte{}
	for i := 63; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}
func dbims(v d) string {
	out := []byte{}
	for i := 63; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}
func ubims(v u) string {
	out := []byte{}
	for i := 63; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}

func nbims[T Integer](v T) string {
	out := []byte{}
	for i := reflect.TypeOf(v).Bits() - 1; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}

// sibling n count do func
func sibndo[T any](vals []T, sibn int, do func(vals ...T) error) error {
	for i := 0; i+sibn <= len(vals); i += 1 {
		do(vals[i : i+sibn]...)
	}
	return nil
}

// fact 计算任意实数 x 的阶乘，包含非整数
// x! = Γ(x+1)
func Factorial(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 1) {
		return math.NaN()
	}

	// 负整数阶乘无意义
	if x < 0 && math.Trunc(x) == x {
		return math.Inf(1)
	}

	// 阶乘 = Gamma(x+1)
	return Gamma1(x + 1)
}

// Gamma 实现伽马函数 Γ(z)，Lanczos 近似
func Gamma1(z float64) float64 {
	if z < 0.5 {
		// 反射公式 Γ(z) = π / (sin(πz) * Γ(1-z))
		return math.Pi / (math.Sin(math.Pi*z) * Gamma1(1-z))
	}

	// Lanczos 系数 g=7, n=9
	p := []float64{
		0.99999999999980993,
		676.5203681218851,
		-1259.1392167224028,
		771.32342877765313,
		-176.61505070917922,
		12.507343278686905,
		-0.13857109526572012,
		9.9843695780195716e-6,
		1.5056327351493116e-7,
	}

	z -= 1
	x := p[0]
	for i := 1; i < len(p); i++ {
		x += p[i] / (z + float64(i))
	}

	t := z + 7.5
	return math.Sqrt(2*math.Pi) * math.Pow(t, z+0.5) * math.Exp(-t) * x
}

// combinate join every element
func join[T any](vs ...any) (o []T) {
	for _, v := range vs {
		switch a := v.(type) {
		case T:
			o = append(o, a)
		case []T:
			o = append(o, a...)
		default:
			E("unsupported type", tn(v), v)
		}
	}
	return o
}

// bytes end lf number set
func zedlfset(v z, n int) (o z) {
	lfcnt := 0
	for i := 0; i < len(v); i += 1 {
		if v[i] == '\n' {
			lfcnt += 1
		} else {
			break
		}
	}
	if lfcnt >= n {
		return v[:len(v)-(lfcnt-n)]
	} else {
		return append(v, reuu('\n', n-lfcnt)...)
	}
}
func abis(a any, start, end int) (out s) {
	return s(abiz(a, start, end))
}
func abiz(a any, start, end int) (out z) {
	switch v := a.(type) {
	case int:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case int8:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case int16:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case int32:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case int64:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint8:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint16:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint32:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint64:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case float32:
		vu := math.Float32bits(v)
		for i := end - 1; i >= 0; i -= 1 {
			if vu&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case float64:
		vu := math.Float64bits(v)
		for i := end - 1; i >= 0; i -= 1 {
			if vu&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case []byte: //bit左0右高
		pos := start / 8
		if start%8 != 0 {
			for i := start % 8; i < 8; i += 1 {
				if v[pos]&(1<<i) != 0 {
					out = append(out, '1')
				} else {
					out = append(out, '0')
				}
			}
			pos += 1
		}
		i := pos
		for ; i < end/8 && i < len(v); i += 1 {
			for j := 0; j < 8; j += 1 {
				if v[i]&(1<<j) != 0 {
					out = append(out, '1')
				} else {
					out = append(out, '0')
				}
			}
		}
		if end%8 != 0 && i < len(v) {
			for j := 0; j < end%8; j += 1 {
				if v[i]&(1<<j) != 0 {
					out = append(out, '1')
				} else {
					out = append(out, '0')
				}
			}
			pos += 1
		}
	}
	return out
}

// bit string to uint64
func bisu(a s) (out u) {
	for i := 0; i < len(a); i += 1 {
		if a[i] == '1' {
			out |= 1 << (len(a) - i - 1)
		}
	}
	return out
}

// bit string to int64; ball 表示是否是全二进制位, 是全部是时第一位是1表示负数;
func bisd(a s, bsign bool) (out d) {
	for i := 0; i < len(a); i += 1 {
		if bsign && i == 0 && a[i] == '1' {
			for j := 64 - len(a); j < 64; j += 1 {
				out |= 1 << j
			}
			continue
		}
		if a[i] == '1' {
			out |= 1 << (len(a) - i - 1)
		}
	}
	return out
}

// int64 sign by bit count
func dsin(v d, n int) (out d) {
	if v&(1<<(n-1)) != 0 {
		for j := 64 - n; j < 64; j += 1 {
			v |= 1 << j
		}
	}
	return v
}

// int sign by bit count
func Isin(v int, n int) (out int) {
	if v&(1<<(n-1)) != 0 {
		for j := reflect.TypeOf(v).Bits() - n; j < reflect.TypeOf(v).Bits(); j += 1 {
			v |= 1 << j
		}
	}
	return v
}

func bof(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func bof4(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// bool 转换数值都是0假1真,其它也是假
func bonum[T Number](a bool) T {
	if a {
		return 1
	}
	return 0
}

// number slice to string bytes
func NumSliceSZ(a any) []byte {
	var spr z
	switch a.(type) {
	case []string:
		spr = append(spr, zpslint[string](a)...)
	case [][]string:
		spr = append(spr, zpslint[string](a)...)
	case [][][]string:
		spr = append(spr, zpslint[string](a)...)
	case [][][][]string:
		spr = append(spr, zpslint[string](a)...)
	case []int:
		spr = append(spr, zpslint[int](a)...)
	case [][]int:
		spr = append(spr, zpslint[int](a)...)
	case [][][]int:
		spr = append(spr, zpslint[int](a)...)
	case [][][][]int:
		spr = append(spr, zpslint[int](a)...)
	case []uint:
		spr = append(spr, zpslint[uint](a)...)
	case [][]uint:
		spr = append(spr, zpslint[uint](a)...)
	case [][][]uint:
		spr = append(spr, zpslint[uint](a)...)
	case [][][][]uint:
		spr = append(spr, zpslint[uint](a)...)
	case []int8, [][]int8, [][][]int8, [][][][]int8:
		spr = append(spr, zpslint[int8](a)...)
	case []int16, [][]int16, [][][]int16, [][][][]int16:
		spr = append(spr, zpslint[int16](a)...)
	case []int32, [][]int32, [][][]int32, [][][][]int32:
		spr = append(spr, zpslint[int32](a)...)
	case []int64, [][]int64, [][][]int64, [][][][]int64:
		spr = append(spr, zpslint[int64](a)...)
	case []uint8, [][]uint8, [][][]uint8, [][][][]uint8:
		spr = append(spr, zpslint[uint8](a)...)
	case []uint16, [][]uint16, [][][]uint16, [][][][]uint16:
		spr = append(spr, zpslint[uint16](a)...)
	case []uint32, [][]uint32, [][][]uint32, [][][][]uint32:
		spr = append(spr, zpslint[uint32](a)...)
	case []uint64, [][]uint64, [][][]uint64, [][][][]uint64:
		spr = append(spr, zpslint[uint64](a)...)
	case []float32, [][]float32, [][][]float32, [][][][]float32:
		spr = append(spr, zpslint[float32](a)...)
	case []float64, [][]float64, [][][]float64, [][][][]float64:
		spr = append(spr, zpslint[float64](a)...)
	default:
		E("type error", tn(a), a)
	}
	return spr
}

// bytes print slice not type
func zpslint[T any](a any) (out z) {
	switch av := a.(type) {
	case []T:
		out = append(out, []byte("{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte(as(bv))...)
		}
		out = append(out, []byte("}")...)
	case [][]T:
		out = append(out, []byte("{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte(as(cv))...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][]T:
		out = append(out, []byte("{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte(as(dv))...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][][]T:
		out = append(out, []byte("{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte("{")...)
					for ei, ev := range dv {
						if ei > 0 {
							out = append(out, []byte(",")...)
						}
						out = append(out, []byte(as(ev))...)
					}
					out = append(out, []byte("}")...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	default:
		return z(fmt.Sprintf("%#v", a))
	}
	return out
}

// 平年与闰年每月天数
var monthDays = [][]byte{
	{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}, // 平年
	{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}, // 闰年
}

// 判断闰年
func isLeap(year uint64) bool {
	if year%400 == 0 {
		return true
	}
	if year%100 == 0 {
		return false
	}
	return year%4 == 0
}

// UTC日期转从1970-01-01 00:00 UTC开始的秒数
func DateWithTagToUTCSecs(year, month, day uint64, utctag byte) (uint64, error) {
	// 简单合法性校验
	if month < 1 || month > 12 {
		return 0, fmt.Errorf("月份非法")
	}
	md := monthDays[0]
	if isLeap(year) {
		md = monthDays[1]
	}
	if day < 1 || day > u(md[month-1]) {
		return 0, fmt.Errorf("日期非法")
	}
	var totalDays uint64 = 0
	// 1. 累加 1970 ~ year-1 年的总天数
	for y := u(1970); y < year; y++ {
		if isLeap(y) {
			totalDays += 366
		} else {
			totalDays += 365
		}
	}
	// 2. 累加当年 1月 ~ month-1 月的天数
	for m := u0; m < month-1; m++ {
		totalDays += uint64(md[m])
	}
	// 3. 加上日期（日期从1开始，当天0点不加当天整天）
	totalDays += uint64(day - 1)
	// 4. 转秒数
	seconds := totalDays * 86400
	if utctag != 'U' {
		seconds -= LocalTimezoneSecs
	}
	return seconds, nil
}

// UTC日期转从1970-01-01 00:00 UTC开始的秒数
func UTCDateToUTCSecs(year, month, day uint64) (uint64, error) {
	// 简单合法性校验
	if month < 1 || month > 12 {
		return 0, fmt.Errorf("月份非法")
	}
	md := monthDays[0]
	if isLeap(year) {
		md = monthDays[1]
	}
	if day < 1 || day > u(md[month-1]) {
		return 0, fmt.Errorf("日期非法")
	}
	var totalDays uint64 = 0
	// 1. 累加 1970 ~ year-1 年的总天数
	for y := u(1970); y < year; y++ {
		if isLeap(y) {
			totalDays += 366
		} else {
			totalDays += 365
		}
	}
	// 2. 累加当年 1月 ~ month-1 月的天数
	for m := u0; m < month-1; m++ {
		totalDays += uint64(md[m])
	}
	// 3. 加上日期（日期从1开始，当天0点不加当天整天）
	totalDays += uint64(day - 1)
	// 4. 转秒数
	seconds := totalDays * 86400
	return seconds, nil
}

// 日期转从1970-01-01 00:00 UTC开始的秒数
func LocalDateToUTCSecs(year, month, day uint64) (uint64, error) {
	// 简单合法性校验
	if month < 1 || month > 12 {
		return 0, fmt.Errorf("月份非法")
	}
	md := monthDays[0]
	if isLeap(year) {
		md = monthDays[1]
	}
	if day < 1 || day > u(md[month-1]) {
		return 0, fmt.Errorf("日期非法")
	}
	var totalDays uint64 = 0
	// 1. 累加 1970 ~ year-1 年的总天数
	for y := u(1970); y < year; y++ {
		if isLeap(y) {
			totalDays += 366
		} else {
			totalDays += 365
		}
	}
	// 2. 累加当年 1月 ~ month-1 月的天数
	for m := u0; m < month-1; m++ {
		totalDays += uint64(md[m])
	}
	// 3. 加上日期（日期从1开始，当天0点不加当天整天）
	totalDays += uint64(day - 1)
	// 4. 转秒数
	seconds := totalDays*86400 - LocalTimezoneSecs
	if seconds < 0 {
		E("local time error", year, month, day)
	}
	return seconds, nil
}

// UTC秒钟到本地显示时间
func UTCSecsToLocalDate(sec uint64) (year, month, day uint64, week string) {
	sec += LocalTimezoneSecs
	return SecsToDate(sec)
}

// UTC秒到UTC显示时间, 本地秒到本地显示时间, 根据总秒数计算 年、月、日、星期
func SecsToDate(sec uint64) (year, month, day uint64, week string) {
	// 一天总秒数
	const daySec = 24 * 60 * 60
	// 1970-01-01 是星期四
	weekMap := []string{"星期四", "星期五", "星期六", "星期日", "星期一", "星期二", "星期三"}
	// 1. 计算总天数
	days := sec / daySec
	// 2. 计算星期
	weekIdx := days % 7
	week = weekMap[weekIdx]
	// 3. 推算年份
	y := u(1970)
	for {
		var yDays int
		if isLeap(y) {
			yDays = 366
		} else {
			yDays = 365
		}
		if days >= uint64(yDays) {
			days -= uint64(yDays)
			y++
		} else {
			break
		}
	}
	year = y
	// 4. 推算月份
	md := monthDays[0]
	if isLeap(year) {
		md = monthDays[1]
	}
	m := u0
	for m < 12 {
		d := uint64(md[m])
		if days >= d {
			days -= d
			m++
		} else {
			break
		}
	}
	month = m + 1 // 月份从1开始
	day = uint64(days) + 1
	return
}

// 秒钟后面数值bytes转nanosecond, v不确定能不能append,所以不要append;
func secdotn2nano(v []byte) (uint64, error) {
	if len(v) > 9 {
		return 0, e("number error for second dot time to nanaosecond")
	}
	out := szu(v)
	for i := len(v); i < 9; i += 1 {
		out *= 10
	}
	dpr("secdotn2nano", s(v), out)
	return out, nil
}

func SizeOf(a any) int16 {
	return int16(unsafe.Sizeof(a))
}

func U2sStr(vs []uint16) string {
	us := utf16.Decode(vs)
	return s(us)
}
func Utf16leStr(b []byte) string {
	// 1. 按字节数转 uint16
	u16s := make([]uint16, len(b)/2)
	for i := 0; i < len(u16s); i++ {
		u16s[i] = binary.LittleEndian.Uint16(b[i*2:])
	}
	// 2. UTF-16 解码为 rune
	runes := utf16.Decode(u16s)
	// 3. rune 强转 string 就是最终字符串
	return string(runes)
}
func Utf16beStr(b []byte) string {
	// 1. 按字节数转 uint16
	u16s := make([]uint16, len(b)/2)
	for i := 0; i < len(u16s); i++ {
		u16s[i] = binary.BigEndian.Uint16(b[i*2:])
	}
	// 2. UTF-16 解码为 rune
	runes := utf16.Decode(u16s)
	// 3. rune 强转 string 就是最终字符串
	return string(runes)
}
func StrUtf16(v string) (b []uint16) {
	// 1. 按字节数转 uint16
	return utf16.Encode([]rune(v))
}
func StrUtf16le(v string) (b []byte) {
	// 1. 按字节数转 uint16
	vs := utf16.Encode([]rune(v))
	for _, v := range vs {
		b = append(b, uu(v))
		b = append(b, uu(v>>8))
	}
	return b
}
func StrUtf16be(v string) (b []byte) {
	// 1. 按字节数转 uint16
	vs := utf16.Encode([]rune(v))
	for _, v := range vs {
		b = append(b, uu(v>>8))
		b = append(b, uu(v))
	}
	return b
}
func I4sStr(v []int32) string {
	return s(v)
}
func U4sStr(vs []uint32) string {
	var rs []int32
	for _, v := range vs {
		rs = append(rs, int32(v))
	}
	return s(rs)
}
func Utf16leRunes(vs []uint16) []int32 {
	var rs []int32
	for i := 0; i < len(vs); i += 1 {
		if vs[i] >= 0xd800 {
			rs = append(rs, (int32(vs[i]-0xdc00)&0x3FF)+(int32(vs[i+1]-0xd800)<<10))
			i += 1
		} else {
			rs = append(rs, int32(vs[i]))
		}
	}
	return rs
}
func Utf16beRunes(vs []uint16) []int32 {
	var rs []int32
	for i := 0; i < len(vs); i += 1 {
		if vs[i] >= 0xd800 {
			rs = append(rs, (int32(vs[i]-0xd800)<<10)+(int32(vs[i+1]-0xdc00)&0x3FF))
			i += 1
		} else {
			rs = append(rs, int32(vs[i]))
		}
	}
	return rs
}
func U4sRunes(vs []uint32) []int32 {
	var rs []int32
	for _, v := range vs {
		rs = append(rs, int32(v))
	}
	return rs
}
func Utf32leStr(b []byte) string {
	// 1. 按字节数转 uint16
	u32s := make([]int32, len(b)/4)
	for i := 0; i < len(u32s); i++ {
		u32s[i] = int32(binary.LittleEndian.Uint32(b[i*4:]))
	}
	// 2. rune 强转 string 就是最终字符串
	return string(u32s)
}
func Utf32beStr(b []byte) string {
	// 1. 按字节数转 uint16
	u32s := make([]int32, len(b)/4)
	for i := 0; i < len(u32s); i++ {
		u32s[i] = int32(binary.BigEndian.Uint32(b[i*4:]))
	}
	// 2. rune 强转 string 就是最终字符串
	return string(u32s)
}
func StrUtf32(v string) (b []int32) {
	// 1. 按字节数转 uint16
	return []rune(v)
}
func StrUtf32le(v string) (b []byte) {
	// 1. 按字节数转 uint16
	vs := []rune(v)
	for _, v := range vs {
		b = append(b, uu(v))
		b = append(b, uu(v>>8))
		b = append(b, uu(v>>16))
		b = append(b, uu(v>>24))
	}
	return b
}
func StrUtf32be(v string) (b []byte) {
	// 1. 按字节数转 uint16
	vs := []rune(v)
	for _, v := range vs {
		b = append(b, uu(v>>24))
		b = append(b, uu(v>>16))
		b = append(b, uu(v>>8))
		b = append(b, uu(v))
	}
	return b
}

func capd(v any) int64 {
	return int64(reflect.ValueOf(v).Cap())
}

func capd4(v any) int32 {
	return int32(reflect.ValueOf(v).Cap())
}

func capd2(v any) int16 {
	return int16(reflect.ValueOf(v).Cap())
}

func capdd(v any) int8 {
	return int8(reflect.ValueOf(v).Cap())
}

func capu(v any) uint64 {
	return uint64(reflect.ValueOf(v).Cap())
}

func capu4(v any) uint32 {
	return uint32(reflect.ValueOf(v).Cap())
}

func capu2(v any) uint16 {
	return uint16(reflect.ValueOf(v).Cap())
}

func capuu(v any) uint8 {
	return uint8(reflect.ValueOf(v).Cap())
}

// fibFast 快速倍增 O(logn)，F(0)=0, F(1)=1
func fibFast(n int64) uint64 {
	var dfs func(int64) (uint64, uint64)
	dfs = func(n int64) (uint64, uint64) {
		if n == 0 {
			return 0, 1
		}
		a, b := dfs(n >> 1)
		c := a * (2*b - a)
		d := a*a + b*b
		if n&1 == 1 {
			return d, c + d
		}
		return c, d
	}
	val0, _ := dfs(n)
	return val0
}

// FibBig 快速倍增 + 大整数，O(logn)
func fibBig(n int64) *big.Int {
	var dfs func(int64) (*big.Int, *big.Int)
	zero := big.NewInt(0)
	one := big.NewInt(1)

	dfs = func(n int64) (*big.Int, *big.Int) {
		if n == 0 {
			return zero, one
		}
		a, b := dfs(n >> 1)

		// c = a*(2b - a)
		twoB := new(big.Int).Lsh(b, 1)
		twoB.Sub(twoB, a)
		c := new(big.Int).Mul(a, twoB)

		// d = a² + b²
		a2 := new(big.Int).Mul(a, a)
		b2 := new(big.Int).Mul(b, b)
		d := new(big.Int).Add(a2, b2)

		if n&1 == 1 {
			sum := new(big.Int).Add(c, d)
			return d, sum
		}
		return c, d
	}
	val0, _ := dfs(n)
	return val0
}

// StieltjesGamma 快速计算第n个斯蒂尔杰斯常数 γₙ
// 收敛加速，默认精度 1e-12，n ≥ 0
func StieltjesGamma(n d) float64 {
	if n < 0 {
		return math.NaN()
	}

	// 分界点：小项直接求和，大项渐近收尾
	const split = 800
	sum := 0.0

	// 1. 有限项精确求和
	for k := 1; k <= split; k++ {
		lk := math.Log(float64(k))
		sum += math.Pow(lk, float64(n)) / float64(k)
	}

	// 2. 渐近余项校正（替代无穷求和，极速收敛）
	L := math.Log(split)
	m := float64(n)
	next := m + 1

	// 主尾项
	term := math.Pow(L, next) / next

	// 一阶欧拉麦克劳林修正项（大幅提升精度）
	corr := 0.5 * math.Pow(L, m) / float64(split)

	return sum - term + corr
}

func snumq(a string) (b bool) {
	if len(a) == 0 {
		return false
	}
	for _, c := range a {
		if !(c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// decode hex text or file
func dehextf(hexa string) (out []byte) {
	hexstr := hexa
	if fie(hexstr) {
		hexstr = s(fir(hexstr))
	}
	if si(hexstr, ",") != -1 {
		ls := ssp(hexstr, ",")
		zv := []byte{}
		for _, he := range ls {
			he = strs(he)
			he = strr(he, "[{()}]")
			he = strl(he, "[{()}]0x")
			zv = append(zv, byte(hI(he)))
		}
		return zv
	} else if si(hexstr, " ") != -1 {
		ls := ssp(hexstr, " ")
		zv := []byte{}
		for _, he := range ls {
			he = strs(he)
			he = strr(he, "[{()}],")
			he = strl(he, "[{()}]0x,")
			zv = append(zv, byte(hI(he)))
		}
		return zv
	} else {
		zv := []byte{}
		hexstr = str(hexstr, "[{()}]0x,")
		for i := 0; i+2 < len(hexstr); i += 2 {
			if hexstr[i] >= '0' && hexstr[i] <= '9' || hexstr[i] >= 'a' && hexstr[i] <= 'f' || hexstr[i] >= 'A' && hexstr[i] <= 'F' {
				zv = append(zv, byte(hI(hexstr[i:i+2])))
			}
		}
		return zv
	}
}

// Sort 入口函数
func Sort[T any](a []T, cmpf func(a, b T) int, shiftf func(i, j int)) {
	n := len(a)
	if n <= 1 {
		return
	}
	// 最大递归深度：log2(n) * 2
	maxDepth := bits.Len(uint(n)) * 2
	introSort(a, 0, n, maxDepth, cmpf, shiftf)
}

// introSort 主逻辑：快排+堆排序兜底
func introSort[T any](a []T, lo, hi, depth int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	for {
		size := hi - lo
		// 小数组直接插入排序
		if size <= 12 {
			insertionSort(a, lo, hi, cmpf, shiftf)
			return
		}
		// 递归过深切换堆排序
		if depth == 0 {
			heapSort(a, lo, hi, cmpf, shiftf)
			return
		}
		depth--

		// 三数取中选基准，优化有序数组性能
		mid := lo + (size >> 1)
		median3(a, lo, mid, hi-1, cmpf, shiftf)
		pivot := partition(a, lo, hi-1, cmpf, shiftf)

		// 尾递归优化：短段递归、长段循环，减少栈开销
		introSort(a, pivot+1, hi, depth, cmpf, shiftf)
		hi = pivot
	}
}

// 插入排序：短数组极快
func insertionSort[T any](a []T, lo, hi int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	for i := lo + 1; i < hi; i++ {
		for j := i; j > lo && cmpf(a[j], a[j-1]) < 0; j-- {
			a[j], a[j-1] = a[j-1], a[j]
			if shiftf != nil {
				shiftf(j, j-1)
			}
		}
	}
}

// 堆排序：最坏O(n log n)兜底
func heapSort[T any](a []T, lo, hi int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	n := hi - lo
	// 建堆
	for i := n/2 - 1; i >= 0; i-- {
		siftDown(a, i, n, lo, cmpf, shiftf)
	}
	// 出堆
	for i := n - 1; i > 0; i-- {
		a[lo], a[lo+i] = a[lo+i], a[lo]
		siftDown(a, 0, i, lo, cmpf, shiftf)
	}
}

func siftDown[T any](a []T, root, n, lo int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	for {
		left := root*2 + 1
		if left >= n {
			break
		}
		child := left
		if right := left + 1; right < n && cmpf(a[lo+left], a[lo+right]) < 0 {
			child = right
		}
		if cmpf(a[lo+root], a[lo+child]) >= 0 {
			break
		}
		a[lo+root], a[lo+child] = a[lo+child], a[lo+root]
		if shiftf != nil {
			shiftf(lo+root, lo+child)
		}
		root = child
	}
}

// 三数取中优化基准
func median3[T any](a []T, l, m, r int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	if cmpf(a[m], a[l]) < 0 {
		a[l], a[m] = a[m], a[l]
		if shiftf != nil {
			shiftf(l, m)
		}
	}
	if cmpf(a[r], a[m]) < 0 {
		a[m], a[r] = a[r], a[m]
		if shiftf != nil {
			shiftf(m, r)
		}
	}
	if cmpf(a[m], a[l]) < 0 {
		a[l], a[m] = a[m], a[l]
		if shiftf != nil {
			shiftf(l, m)
		}
	}
	// 基准放到r-1位置，分区时直接取用
	a[m], a[r-1] = a[r-1], a[m]
}

// Lomuto 分区
func partition[T any](a []T, l, r int, cmpf func(a, b T) int, shiftf func(i, j int)) int {
	pivot := a[r-1]
	i := l
	for j := l; j < r-1; j++ {
		if cmpf(a[j], pivot) < 0 {
			a[i], a[j] = a[j], a[i]
			if shiftf != nil {
				shiftf(i, j)
			}
			i++
		}
	}
	a[i], a[r-1] = a[r-1], a[i]
	return i
}

/*
//slice value serial; 可以+;

//unique value set; 可以+-

//1层 hash addr, 2层 名字地址列表 3层 名字数据

type NumKey[T Number] struct {

}
func OpenNumKey[T Number](path string) (nk *NumKey) {
	nk=&NumKey{}

	return nk
}
func (nk *NumKey[T])Add(num T) {

}
func (nk *NumKey[T])Del(num T) (ok bool) {

}
func (nk *NumKey[T])Exist(num T) (ok bool) {

}
func (nk *NumKey[T])Save() (ok bool) {

}




//(1bit log add or del)(other bitds number)
type LogKey[T any] struct {
	vals []T
	beglen int
}

func OpenLogNumKey[T any](lognumkeypath string) (lk *LogKey) {
	lk=&LogKey[T]{}
	f:=openf(lognumkeypath)
	if f!=nil {
		pos:=0
		for {
			var gobdatalen [4]byte
			n1,rde1:=f.Read(gobdatalen)
			if rde1==nil {
				gl:=zu4(gobdatalen)
				buf:=make([]byte, gl)
				n2,rde2=f.Read(buf)
				if rde2==nil {
					pos+=n1+n2
					var rl []T
					gob.NewDecoder(bytes.NewReader(buf)).Decode(&rl)
					lk.vals=append(lk.vals, rl...)
				}else{
					f.Truncate(pos)
					break
				}
			}else{
				f.Truncate(pos)
				break
			}
		}
	}
	return lk
}

func (lk *LogKey[T]) Add(key T) {
	lk.vals=append(lk.vals, key)
}

func (lk *LogKey[T]) Del(key T) {

}

func (lk *LogKey[T]) Exist(key T) {

}

func (lk *LogKey[T]) Sort() (out []T) {

}

func (lk *LogKey[T]) Save() (er error) {

}

func (lk *LogKey[T]) Rewrite() (er error) {

}


type LogKeyValue struct {

}

func (lkv *LogKeyValue)Add(key )








*/

func HtmlToText(in_text_u8 []byte) (text []byte) {
	out_text_u8 := make([]byte, 0, 4096)
	for i := 0; i < len(in_text_u8); i++ {
		switch in_text_u8[i] {
		case '<':
			i++
			tagname := make([]byte, 0, 12)
			var bendtag bool
			var bsingletag bool
			var srcval string
			if bytes.HasPrefix(in_text_u8[i:], []byte("!--")) {
				i = i + bytes.Index(in_text_u8[i:], []byte("-->")) + 2
			} else {
				for i < len(in_text_u8) && (in_text_u8[i] == ' ' || in_text_u8[i] == '\r' || in_text_u8[i] == '\n' || in_text_u8[i] == '\t') {
					i++
				}
				if i < len(in_text_u8) && bytes.HasPrefix(in_text_u8[i:], []byte("/")) {
					bendtag = true
					i += 1
				}
				for i < len(in_text_u8) && !ruisa(rune(in_text_u8[i])) {
					i++
				}
				for i < len(in_text_u8) && (ruisa(rune(in_text_u8[i])) || unicode.IsDigit(rune(in_text_u8[i]))) {
					tagname = append(tagname, byte(unicode.ToLower(rune(in_text_u8[i]))))
					i++
				}

				var attrname, attrval []byte
				preIsAttrNme := false
				for i < len(in_text_u8) {
					if preIsAttrNme == false && ruisa(rune(in_text_u8[i])) {
						attrname = attrname[:0]
						for i < len(in_text_u8) && (ruisa(rune(in_text_u8[i])) || unicode.IsDigit(rune(in_text_u8[i]))) {
							attrname = append(attrname, in_text_u8[i])
							i++
						}
						preIsAttrNme = true
					} else if in_text_u8[i] == ' ' || in_text_u8[i] == '\r' || in_text_u8[i] == '\n' || in_text_u8[i] == '\t' {
						i += 1
						continue
					} else if in_text_u8[i] == '=' {
						i++
					} else if preIsAttrNme == true && ruisa(rune(in_text_u8[i])) || unicode.IsDigit(rune(in_text_u8[i])) {
						attrval = attrval[:0]
						for i < len(in_text_u8) && !(in_text_u8[i] == ' ' || in_text_u8[i] == '>') {
							attrval = append(attrval, in_text_u8[i])
							i++
						}
						if i < len(in_text_u8) && (in_text_u8[i] == ' ' || in_text_u8[i] == '>') {
							i++
						}
						if string(attrname) == "src" {
							srcval = string(attrval)
						}
						preIsAttrNme = false
					} else if in_text_u8[i] == '\'' {
						attrval = attrval[:0]
						i++
						for i < len(in_text_u8) && !(in_text_u8[i] == '\'' || in_text_u8[i] == '>') {
							attrval = append(attrval, in_text_u8[i])
							i++
						}
						if i < len(in_text_u8) && (in_text_u8[i] == '\'' || in_text_u8[i] == '>') {
							i++
						}
						if string(attrname) == "src" {
							srcval = string(attrval)
						}
						preIsAttrNme = false
					} else if in_text_u8[i] == '"' {
						attrval = attrval[:0]
						i++
						for i < len(in_text_u8) && !(in_text_u8[i] == '"' || in_text_u8[i] == '>') {
							attrval = append(attrval, in_text_u8[i])
							i++
						}
						if i < len(in_text_u8) && (in_text_u8[i] == '"' || in_text_u8[i] == '>') {
							i++
						}
						if string(attrname) == "src" {
							srcval = string(attrval)
						}
						preIsAttrNme = false
					} else if in_text_u8[i] == '/' {
						i++
						bsingletag = true
					} else if in_text_u8[i] != '>' {
						i++
						preIsAttrNme = false
					} else {
						break
					}
				}
				out_text_u8 = append(out_text_u8, []byte(srcval)...)
				if false {
					panic(srcval)
				}
			}
			if bsingletag {
				bendtag = true
			}
			if bendtag == false && (string(tagname) == "style" || string(tagname) == "script") {
				for i < len(in_text_u8) {
					if i+8 < len(in_text_u8) && zcmpi(in_text_u8[i:i+8], []byte("</style>")) || i+9 < len(in_text_u8) && zcmpi(in_text_u8[i:i+9], []byte("</script>")) { // || i+11 < len(in_text_u8) && zcmpi(in_text_u8[i:i+11], []byte("</textarea>")) {
						i = i + bytes.Index(in_text_u8[i:], []byte{'>'})
						break
					} else {
						i++
					}
				}
			}
			if bendtag == true {
				if string(tagname) == "td" {
					out_text_u8 = append(out_text_u8, '\t')
				}
				if string(tagname) == "tr" || string(tagname) == "p" || string(tagname) == "div" {
					out_text_u8 = append(out_text_u8, '\n')
				}
				if string(tagname) == "span" {
					out_text_u8 = append(out_text_u8, ' ')
				}
			}
			continue
		case '>':
			continue
		case '&':
			htmlsymval := make([]byte, 0)
			if i+1 < len(in_text_u8) && in_text_u8[i+1] == '#' {
				if i+2 < len(in_text_u8) && unicode.ToLower(rune(in_text_u8[i+2])) == 'x' {
					htmlsymval = make([]byte, 0)
					htmlsymval = append(htmlsymval, []byte("&#x")...)
					i += 3
					for i < len(in_text_u8) {
						if unicode.ToLower(rune(in_text_u8[i])) >= 'a' && unicode.ToLower(rune(in_text_u8[i])) <= 'f' || unicode.ToLower(rune(in_text_u8[i])) >= '0' && unicode.ToLower(rune(in_text_u8[i])) <= '9' {
							htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
							i++
						} else {
							if in_text_u8[i] == ';' {
								htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
								i++
							}
							break
						}
						if len(htmlsymval) > MAXHTMLNAMETAG {
							break
						}
					}

					spechval, bspechval := specialcharmap.Load(string(htmlsymval))
					if bspechval {
						out_text_u8 = append(out_text_u8, []byte(spechval.(string))...)
					} else {
						indnumsym := bytes.Index(htmlsymval, []byte{byte('#')})
						indsemicolon := bytes.Index(htmlsymval, []byte{byte(';')})
						if indnumsym != -1 && indsemicolon != -1 && indnumsym < indsemicolon {
							hexnum := htmlsymval[indnumsym+2 : indsemicolon]
							ucode, _ := strconv.ParseInt(string(hexnum), 16, 32)
							ucode2 := rune(ucode)
							out_text_u8 = append(out_text_u8, []byte(string(ucode2))...)
						} else {
							out_text_u8 = append(out_text_u8, []byte(htmlsymval)...)
						}
					}
				} else {
					htmlsymval = make([]byte, 0, 8)
					htmlsymval = append(htmlsymval, []byte("&#")...)
					i += 2
					for i < len(in_text_u8) {
						if unicode.ToLower(rune(in_text_u8[i])) >= '0' && unicode.ToLower(rune(in_text_u8[i])) <= '9' {
							htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
							i++
						} else {
							if in_text_u8[i] == ';' {
								htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
								i++
							}
							break
						}
						if len(htmlsymval) > MAXHTMLNAMETAG {
							break
						}
					}

					spechrval, bspechrval := specialcharmap.Load(string(htmlsymval))
					if bspechrval {
						out_text_u8 = append(out_text_u8, spechrval.(string)...)
					} else {
						if bytes.Index(htmlsymval, []byte{byte('#')}) != -1 && bytes.Index(htmlsymval, []byte{byte(';')}) != -1 {
							codenum := htmlsymval[bytes.Index(htmlsymval, []byte{byte('#')})+1 : bytes.Index(htmlsymval, []byte{byte(';')})]
							ucode, _ := strconv.ParseInt(string(codenum), 10, 32)
							ucode2 := rune(ucode)
							out_text_u8 = append(out_text_u8, []byte(string(ucode2))...)
						}
					}
				}
			} else {
				htmlsymval = make([]byte, 0)
				htmlsymval = append(htmlsymval, '&')
				i++
				for i < len(in_text_u8) {
					if in_text_u8[i] >= 0x61 && in_text_u8[i] <= 0x7a || in_text_u8[i] >= 0x41 && in_text_u8[i] <= 0x5a || in_text_u8[i] >= 0x30 && in_text_u8[i] <= 0x39 {
						htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
						i++
						if len(htmlsymval) > MAXHTMLNAMETAG {
							break
						}
					} else {
						if in_text_u8[i] == ';' {
							htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
							i++
						}
						break
					}
				}
				spechrval, bspechrval := specialcharmap.Load(string(htmlsymval))
				if bspechrval {
					out_text_u8 = append(out_text_u8, []byte(spechrval.(string))...)
				} else {
					out_text_u8 = append(out_text_u8, htmlsymval...)
				}
			}
			i-- //避免for ++ 越过
			break
		default:
			out_text_u8 = append(out_text_u8, in_text_u8[i])
		}
	}
	return out_text_u8
}

func HtmlLinks(pagehtml []byte, pageurl string) map[string]bool {
	atagre := regexp.MustCompile("(?ism)<a\\s+[^>]*href=([^> \\t]+)[^>]*>.*?</a>")
	maes := atagre.FindAllSubmatchIndex(pagehtml, -1)
	urlset := make(map[string]bool, 0)
	for i := len(maes) - 1; i >= 0; i -= 1 {
		urlstr := string(pagehtml[maes[i][2]:maes[i][3]])
		if urlstr[0] == '\'' {
			urlstr = urlstr[1:]
			if strings.Index(urlstr, "'") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, "'")]
			} else if strings.Index(urlstr, " ") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, " ")]
			} else if strings.Index(urlstr, ">") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, ">")]
			}
		} else if urlstr[0] == '"' {
			urlstr = urlstr[1:]
			if strings.Index(urlstr, "\"") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, "\"")]
			} else if strings.Index(urlstr, " ") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, " ")]
			} else if strings.Index(urlstr, ">") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, ">")]
			}
		}
		fullurl := UrlAbs(urlstr, pageurl)
		if spre(fullurl, "http://") || spre(fullurl, "https://") {
			urlset[string(fullurl)] = true
		}
	}
	return urlset
}

func FileRemoveLineByFileLines(filesrc , remove_lines_file string) (rllines []string) {
	ctt1 := fir(filesrc)
	ctt2 := fir(remove_lines_file)
	return StringRemoveLineByStringLines(s(ctt1),s(ctt2))
}
func StringRemoveLineByStringLines(linessrc,rmlines string) (rllines []string) {
	lissrc := ssp(linessrc, "\n")
	rmlis := ssp(rmlines, "\n")
	return StringsRemoveLineByStringsLines(lissrc, rmlis)
}
func StringsRemoveLineByStringsLines(lissrc, rmlis []string) (rllines []string) {
	rmlism:=map[string]bool{}
	for _, li := range rmlis {
		rmlism[li]=true
	}
	for _, li:=range lissrc {
		_, be:=rmlism[li]
		if be==false {
			rllines=append(rllines,li)
		}
	}
	return rllines
}
