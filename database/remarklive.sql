/*
 Navicat Premium Dump SQL

 Source Server         : 10001
 Source Server Type    : MySQL
 Source Server Version : 90400 (9.4.0)
 Source Host           : localhost:3306
 Source Schema         : remarklive

 Target Server Type    : MySQL
 Target Server Version : 90400 (9.4.0)
 File Encoding         : 65001

 Date: 15/06/2026 20:34:46
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for comment
-- ----------------------------
DROP TABLE IF EXISTS `comment`;
CREATE TABLE `comment`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `account` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `content` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `uid` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 37 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of comment
-- ----------------------------
INSERT INTO `comment` VALUES (15, 'ft0001', '拉完了，神人游戏，孕育了无限神人', '1781523678136');
INSERT INTO `comment` VALUES (16, 'ft0001', '难评，GO语言都学完了说非研究生人家不招...................难绷了', '1781523730977');
INSERT INTO `comment` VALUES (17, 'cjj0000', '去！！！！！', '1781524270733');
INSERT INTO `comment` VALUES (18, 'cjj0000', '思念就会重逢。。。。。。。', '1781523496662');
INSERT INTO `comment` VALUES (19, 'cjj0000', '不玩', '1781523678136');
INSERT INTO `comment` VALUES (20, 'cjj0000', '毕业就失业了', '1781523730977');
INSERT INTO `comment` VALUES (21, 'cjj0000', '鸡哥！！！', '1781524861567');
INSERT INTO `comment` VALUES (22, 'cjj0000', 'cs黄鼠狼', '1781524357121');
INSERT INTO `comment` VALUES (23, 'zve6666', '还可以，但是淡水季景色不太行', '1781524641259');
INSERT INTO `comment` VALUES (24, 'zve6666', '夯爆了，一定要去！！！！！', '1781524270733');
INSERT INTO `comment` VALUES (25, 'zve6666', '思念就会重逢', '1781523496662');
INSERT INTO `comment` VALUES (26, 'zve6666', '拉完了', '1781524357121');
INSERT INTO `comment` VALUES (27, '241001', '确实夯爆了，帅！！！', '1781525340151');
INSERT INTO `comment` VALUES (28, '241001', '还有就是不要在下山前不上厕所。。。。下山路上就一个旱厕', '1781524641259');
INSERT INTO `comment` VALUES (29, '241001', '宗主', '1781524861567');
INSERT INTO `comment` VALUES (30, '241001', '纯纯视频机，入门级罢了', '1781525107873');
INSERT INTO `comment` VALUES (31, '241001', '我一定要去！！！', '1781524270733');
INSERT INTO `comment` VALUES (32, '241001', '也就爱弟弟一个优点了', '1781524357121');
INSERT INTO `comment` VALUES (33, 'ft0001', '累。。。。。。', '1781524270733');
INSERT INTO `comment` VALUES (34, 'ft0001', '火影策划还是可以的', '1781523496662');
INSERT INTO `comment` VALUES (35, 'ft0001', '这时候的特朗普看上去还是有领导风范的', '1781525340151');
INSERT INTO `comment` VALUES (36, 'ft0001', '便宜！', '1781525107873');

-- ----------------------------
-- Table structure for leaveword
-- ----------------------------
DROP TABLE IF EXISTS `leaveword`;
CREATE TABLE `leaveword`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `account` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `leaveword` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 6 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of leaveword
-- ----------------------------
INSERT INTO `leaveword` VALUES (1, '241001', '送给你花花CJJ');
INSERT INTO `leaveword` VALUES (3, 'ft0001', '吃吃吃！吃完饭心里就不难受了');
INSERT INTO `leaveword` VALUES (4, 'cjj0000', '人定胜天');
INSERT INTO `leaveword` VALUES (5, 'zve6666', '出彩人生');

-- ----------------------------
-- Table structure for praise
-- ----------------------------
DROP TABLE IF EXISTS `praise`;
CREATE TABLE `praise`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `account` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `pid` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 43 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of praise
-- ----------------------------
INSERT INTO `praise` VALUES (21, 'ft0001', '1781523730977');
INSERT INTO `praise` VALUES (22, 'ft0001', '1781523496662');
INSERT INTO `praise` VALUES (23, 'cjj0000', '1781524270733');
INSERT INTO `praise` VALUES (24, 'cjj0000', '1781523496662');
INSERT INTO `praise` VALUES (25, 'cjj0000', '1781524031594');
INSERT INTO `praise` VALUES (27, 'cjj0000', '1781523678136');
INSERT INTO `praise` VALUES (28, 'cjj0000', '1781523730977');
INSERT INTO `praise` VALUES (29, 'cjj0000', '1781524641259');
INSERT INTO `praise` VALUES (30, 'cjj0000', '1781524861567');
INSERT INTO `praise` VALUES (31, 'zve6666', '1781524641259');
INSERT INTO `praise` VALUES (32, 'zve6666', '1781524270733');
INSERT INTO `praise` VALUES (33, 'zve6666', '1781523496662');
INSERT INTO `praise` VALUES (34, 'zve6666', '1781525107873');
INSERT INTO `praise` VALUES (35, 'zve6666', '1781525340151');
INSERT INTO `praise` VALUES (36, '241001', '1781525340151');
INSERT INTO `praise` VALUES (37, '241001', '1781524641259');
INSERT INTO `praise` VALUES (39, '241001', '1781524270733');
INSERT INTO `praise` VALUES (40, 'ft0001', '1781524641259');
INSERT INTO `praise` VALUES (41, 'ft0001', '1781524270733');
INSERT INTO `praise` VALUES (42, 'ft0001', '1781525340151');

-- ----------------------------
-- Table structure for remarkproject
-- ----------------------------
DROP TABLE IF EXISTS `remarkproject`;
CREATE TABLE `remarkproject`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `title` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `description` varchar(2000) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `type` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `account` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `date` date NOT NULL,
  `pid` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `praise` int NULL DEFAULT NULL,
  `remark` int NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 27 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of remarkproject
-- ----------------------------
INSERT INTO `remarkproject` VALUES (17, '波风水门', '思念就会重逢，火影忍者策划真会说/(ㄒoㄒ)/~~', 'human', '241001', '2026-06-15', '1781523496662', 0, 0);
INSERT INTO `remarkproject` VALUES (18, '火影忍者手游', '夯爆了，神人辈出，人是无法理解神的，神人！！！', 'objects', '241001', '2026-06-15', '1781523678136', 0, 0);
INSERT INTO `remarkproject` VALUES (19, '敲代码', '据说是下一代土木，这工作拉完了', 'thing', '241001', '2026-06-15', '1781523730977', 0, 0);
INSERT INTO `remarkproject` VALUES (20, '苦无', '水门标配，但飞雷神是二代发明的。。。。。。。。。。。。。。。。。。。。。。。。。。。。。。。。', 'objects', 'ft0001', '2026-06-15', '1781524031594', 0, 0);
INSERT INTO `remarkproject` VALUES (21, '萨武神山', '新手级的雪山，值得一爬，我们可以一起去吗？', 'thing', 'ft0001', '2026-06-15', '1781524270733', 0, 0);
INSERT INTO `remarkproject` VALUES (22, '一打七', '宇智波鼬拉完了，为了其他人灭自己族人，有点毛病', 'human', 'ft0001', '2026-06-15', '1781524357121', 0, 0);
INSERT INTO `remarkproject` VALUES (23, '爬嵩山', '累死了，千万千万不要只带一瓶水！！！！！！', 'thing', 'cjj0000', '2026-06-15', '1781524641259', 0, 0);
INSERT INTO `remarkproject` VALUES (24, '蔡徐坤', '。。。。。。没绷住。。。宗主牛掰！！！', 'human', 'cjj0000', '2026-06-15', '1781524861567', 0, 0);
INSERT INTO `remarkproject` VALUES (25, 'zve10二代', '比一代好一点，但是电子快门没有一代的机械快门好', 'objects', 'zve6666', '2026-06-15', '1781525107873', 0, 0);
INSERT INTO `remarkproject` VALUES (26, '特朗普', '特朗普枪击事件，世界名画，夯爆了', 'human', 'zve6666', '2026-06-15', '1781525340151', 0, 0);

-- ----------------------------
-- Table structure for user
-- ----------------------------
DROP TABLE IF EXISTS `user`;
CREATE TABLE `user`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `nick` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `account` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `password` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 8 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of user
-- ----------------------------
INSERT INTO `user` VALUES (2, '希伯利特·昂热', '241001', '123456');
INSERT INTO `user` VALUES (5, '饭桶', 'ft0001', '123456');
INSERT INTO `user` VALUES (6, 'xxx', 'cjj0000', '123456');
INSERT INTO `user` VALUES (7, 'zve-10', 'zve6666', '123456');

SET FOREIGN_KEY_CHECKS = 1;
