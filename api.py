import shutil
import time
import zipfile
from dwebsite.utils.loggings import logger
from django.http import FileResponse
from rest_framework import status
from rest_framework.response import Response
from rest_framework.decorators import api_view
from rest_framework.authtoken.models import Token
from django.contrib.auth.models import User, Group, Permission, ContentType
from django.contrib.auth.hashers import check_password, make_password
from django.core.paginator import Paginator, EmptyPage, PageNotAnInteger
from rest_framework.views import APIView
from dwebsite.redis_client import redis_client
from blog.models import Article, Userinfo, Lanmu, Pinglun, Like, Favourite, PayOrder
from blog.serializer import ArticleSerializer,ArticleListSerializer
from dwebsite import settings
from blog.performance import get_client_ip
from rest_framework import viewsets
from bs4 import BeautifulSoup
from dwebsite import settings
from PIL import Image
from io import BytesIO
from dwebsite.tasks import add,save_image,run_batch_tasks,check_batch_status,process_file
from celery import group
from celery.result import GroupResult
import base64
import datetime
import requests
import os
import json
from celery import shared_task
os.environ['NO_PROXY'] = 'https://www.dweb.club/'
hostUrl = 'http://47.116.195.141/'


@api_view(['POST'])
def dweb_login(request):
    username = request.POST['username'],
    password = request.POST['password']
    ##登录逻辑
    user = User.objects.filter(username=username[0])
    if user:
        userinfo = Userinfo.objects.get_or_create(belong=user[0])[0]
        checkPwd = check_password(password, user[0].password)
        if checkPwd:
            pass
        else:
            return Response("pwderr")
        token = Token.objects.get_or_create(user=user[0])[0]
    else:
        return Response('none')

    userinfo_data = {
        'token': token.key,
        'nickname': userinfo.nickName,
        'headImg': userinfo.headImg
    }
    return Response(userinfo_data)


# 注册
@api_view(['POST'])
def dweb_register(request):
    username = request.POST['username']
    password = request.POST['password']
    user = User.objects.filter(username=username)
    if user:
        return Response("repeat")
    else:
        newpassword = make_password(password, username)
        newUser = User(username=username, password=newpassword)
        newUser.save()
    token = Token.objects.get_or_create(user=newUser)
    userinfo = Userinfo.objects.get_or_create(belong=newUser)
    userinfo_data = {
        'token': token.key,
        'nickName': userinfo.nickName,
        'headImg': userinfo.headImg
    }
    return Response(userinfo_data)


##自动登录
@api_view(['POST'])
def dweb_autoLogin(request):
    token = request.POST['token']
    user_token = Token.objects.filter(key=token)
    if token:
        user = user_token[0].user
        userinfo = Userinfo.objects.get(belong=user)
        userinfo_data = {
            'token': token,
            'nickName': userinfo.nickName,
            'headImg': userinfo.headImg
        }
        return Response(userinfo_data)
    else:
        return Response("tokenTimeout")


##登出
@api_view(['POST'])
def dweb_logout(request):
    token = request.POST['token']
    user_token = Token.objects.get(key=token)
    user_token.delete()
    return Response("ok")


##文章内容获取
@api_view(['GET'])
def articleData(request):
    ip = get_client_ip(request)
    if redis_client.get(f"{ip}"):
        count = redis_client.get(f"{ip}")
        logger.info(f"{type(count)}")
        if int(count) > 50:
            return Response("error")
        redis_client.incr(f"{ip}")
    else:
        redis_client.set(ip, 1, ex=60, nx=True)
    logger.info(f"{ip=}")
    article_id = request.GET['article_id']
    article_id = int(article_id)
    article = Article.objects.filter(id=article_id).first()
    if not article:
        return Response("no article exist")
    if redis_client.get("hot_article") is not None:  
         max_view_count = int(redis_client.get("hot_article"))
         db_max_view_count = Article.objects.all().order_by('-view_count').first()
         if max_view_count < db_max_view_count.view_count:
            logger.info(f"{max_view_count=},{db_max_view_count.view_count=} from db more than redis and update redis key")
            redis_client.set("hot_article",db_max_view_count.view_count)
    article.view_count += 1
    article.save()
    article_data = {
        "title": article.title,
        "cover": article.cover,
        "describe": article.describe,
        "content": article.content,
        "nickName": article.belong.username,
        "lanmu": "",
        "pre_id": 0,
        "next_id": 0
    }
    if article.belong_lanmu:
        article_data["lanmu"] = article.belong_lanmu.name
    pre_data = Article.objects.filter(id__lt=article_id)
    if pre_data:
        pre_id = pre_data.first().id
        article_data['pre_id'] = pre_id
    pre_data_low = Article.objects.filter(id__gt=article_id).order_by("id")
    if pre_data_low:
        pre_idlow = pre_data_low.first().id
        article_data['next_id'] = pre_idlow
    return Response(article_data)


##提交文章
@api_view(['POST', 'PUT'])
def add_article(request):
    if request.method == "PUT":
        token = request.POST['token']
        permList = [
            'blog.change.article'
        ]
        checkArticle = userLoginAndPerm(token, permList)
        if checkArticle != "perm_pass":
            return Response(checkArticle)
        lanmu_id = request.POST['lanmu_id']
        article_id = request.POST['article_id']
        lanmu = Lanmu.objects.get(id=lanmu_id),
        article = Article.objects.get(id=article_id)
        article.belong_lanmu = lanmu[0]
        article.save()
        return Response("ok")
    title = request.POST['title']
    describe = request.POST['describe']
    cover = request.POST['cover'],
    content = request.POST['content']
    token = request.POST['token']
    user_token = Token.objects.filter(key=token)
    if len(user_token) == 0:
        return Response("nologin")
    if len(title) == 0:
        return Response("noTitle") 

    ##保存文章 
    newarticle = Article(title=title)
    newarticle.save()
    ##解析富文本html文档    
    soup = BeautifulSoup(content, 'html.parser')
    ##获取所有img标签 图片   
    imgList = soup.find_all('img')
    
    for img in range(0, len(imgList)):     #  一种是远端的图片  比如给一个链接 
        src = imgList[img]['src']
        if "https" in src or "http" in src:
            image = requests.get(src,timeout=10)    # 找到远程图片的地址
            img_data = Image.open(BytesIO(image.content))
            image_name = datetime.datetime.now().strftime('%Y.%m.%d.%H%M%S') + '-' + str(newarticle.id) + '-' + str(img)
            img_data.save('upload/' + image_name + ".png")
            new_src = hostUrl + 'upload/' + image_name + ".png"
            content = content.replace(src, new_src)
            if cover[0] == src:
                cover = new_src
        else:
            image_data = base64.b64decode(src.split(',')[1])
            image_name = datetime.datetime.now().strftime('%Y.%m.%d.%H%M%S') + '-' + str(newarticle.id) + '-' + str(
                img) + '.' + src.split(',')[0].split('/')[1].split(';')[0]
            img_url = os.path.join('upload', image_name).replace('\\', '/')
           # with open(img_url, 'wb') as f:
           #     f.write(image_data)
            save_image.delay(image_data,img_url)
            new_src = hostUrl + img_url
            content = content.replace(src, new_src)
            if cover[0] == src:
                cover = new_src
    newarticle.content = content
    newarticle.describe = describe
    newarticle.cover = cover
    newarticle.belong = user_token[0].user
    newarticle.save()
    return Response('ok')





#文章分页 数据列表
@api_view(['GET'])
def articleList(request):

    page = request.GET['page']
    pageSize = request.GET['pageSize']
    lanmu = request.GET['lanmu']
    if lanmu == "all":
        articles = Article.objects.all()
    elif lanmu == "nobelong":
        articles = Article.objects.filter(belong_lanmu=None)
    else:
        articles = Article.objects.filter(belong_lanmu__name=lanmu)
    total = len(articles) 
    paginator = Paginator(articles, pageSize)
    logger.info(total)
    try:
        articles = paginator.page(page)
    except PageNotAnInteger:
        articles = paginator.page(1)
    except EmptyPage:
        articles = paginator.page(paginator.num_pages)
    serializer = ArticleListSerializer(articles, many=True)
    return Response({'data': serializer.data, 'total': total})



##删除文章
@api_view(['DELETE'])
def deleteArticle(request):
    article_id = request.POST['id']
    token = request.POST['token']
    user_token = Token.objects.filter(key=token)
    if len(user_token) == 0:
        return Response("noLogin")
    user = user_token[0].user
    user_perm = user.has_perm("blog.delete_article")
    if user_perm:
        articles = Article(id=article_id)
        articles.delete()
    else:
        return Response("noperm")
    return Response("ok")



#鉴权
@api_view(['POST'])
def dweb_checkPerm(request):
    print(request.POST)
    token = request.POST['token'],
    content_type = request.POST['contentType'],
    permissions = request.POST['permissions'],
    permissions = json.loads(permissions[0])
    content_type = content_type[0]
    user_token = Token.objects.filter(key=token[0])
    if len(user_token):
        user = user_token[0].user
        for p in permissions:
            strs = content_type.split('_')[1]
            perm_str = content_type.split('_')[0] + '.' + p + "_" + strs
            check = user.has_perm(perm_str)
            if check == False:
                return Response("noperm")
    else:
        return Response("noLogin")
    return Response("ok")


@api_view(['GET', 'POST', 'DELETE', 'PUT'])
def dweb_group(request):
    if request.method == "DELETE":
        name = request.POST['name']
        token = request.POST['token']
        permList = [
            'auth.add_user',
            'auth_delete.user',
            'auth.change.user',
            'auth.view_user'
        ]
        checkUser = userLoginAndPerm(token, permList)
        if checkUser != "perm_pass":
            return Response(checkUser)
        group = Group.objects.get(name=name)
        group.delete()
        return Response("ok")

    if request.method == "GET":
        groups = Group.objects.all()
        groups_data = []
        for i in groups:
            g_item = {
                "name": i.name
            }
            groups_data.append(g_item)
        return Response(groups_data)
    if request.method == "POST":
        token = request.POST['token'],
        permList = [
            'auth.add_user',
            'auth_delete.user',
            'auth.change.user',
            'auth.view_user'
        ]
        juage = userLoginAndPerm(token[0], permList)
        if juage != "perm_pass":
            return Response(juage)

        gourp_name = request.POST['gruop']
        userlist_name = json.loads(request.POST['userlist'])
        group = Group.objects.get(name=gourp_name)

        for i in userlist_name:
            user = User.objects.get(username=i)
            user.groups.add(group)
        return Response("ok")

    if request.method == "PUT":
        token = request.POST['token']
        permList = [
            'auth.add_user',
            'auth_delete.user',
            'auth.change.user',
            'auth.view_user'
        ]
        checkUser = userLoginAndPerm(token, permList)
        if checkUser != 'perm_pass':
            return Response(checkUser)

        new_name = request.POST['new_group']
        perm_list = json.loads(request.POST['perm_list'])

        new_group = Group.objects.filter(name=new_name)
        if len(new_group) > 0:
            return Response("same name")
        else:
            new_group = Group.objects.create(name=new_name)
            for perm in perm_list:
                app_str = perm['content_type'].split('_')[0]
                model_str = perm['content_type'].split('_')[1]
                contentType = ContentType.objects.get(app_label=app_str, model=model_str)
                for method in perm['perm_methods']:
                    codename = method + '_' + model_str
                    permission = Permission.objects.get(content_type=contentType, codename=codename)
                    new_group.permissions.add(permission)
            return Response("ok")


##用户列表获取
@api_view(['GET'])
def dweb_userlist(request):
    user_list = User.objects.all()
    user_list_data = []
    for i in user_list:
        user_item = {
            "name": i.username
        }
        user_list_data.append(user_item)
    return Response(user_list_data)


#检查用户登录与权限   通用函数
def userLoginAndPerm(token, permList):
    user_token = Token.objects.filter(key=token)
    if len(user_token):
        user = user_token[0].user
        for perm_str in permList:
            perm_user = user.has_perm(perm_str)
            if perm_user:
                return 'perm_pass'
            else:
                return 'noperm'
    else:
        return 'nologin'


#栏目设计
@api_view(['GET', 'POST', 'DELETE', 'PUT'])
def dweb_lanmu(request):
    if request.method == "GET":
        lanmu = Lanmu.objects.filter(belong=None)
        lanmu_data = loopGetLanmu(lanmu)
        return Response(lanmu_data)
    if request.method == "PUT":
        token = request.POST['token']
        permList = [
            'blog.add_lanmu',
            'blog_delete.lanmu',
            'blog.change.lanmu',
            'blog.view_lanmu'
        ]
        test = userLoginAndPerm(token, permList)
        if test != "perm_pass":
            return Response(test)
        lanmu_tree = json.loads(request.POST['lanmu_tree'])
        loopSavelLanmu(lanmu_tree, None)

    if request.method == "DELETE":
        token = request.POST['token']
        permList = [
            'blog.delete.lanmu'
        ]
        test = userLoginAndPerm(token, permList)
        if test != "perm_pass":
            return Response(test)
        lanmu_id = request.POST['id']
        search(lanmu_id)
        lanmus = Lanmu.objects.filter(id=lanmu_id)
        lanmus = Lanmu.objects.get(id=lanmu_id)
        lanmus.delete()
        return Response("ok")
    return Response("ok")


#
# 循环保存 栏目树形结构
def search(lanmu_id):
    deleted = Lanmu.objects.get(id=lanmu_id)
    if deleted.belong == None:
        return
    elif len(deleted.belong.name) > 0:
        children = deleted.lanmu_children.all()
        if len(children) > 0:
            for i in range(0, len(children)):
                children[i].belong = deleted.belong
                children[i].save()


def loopGetLanmu(lanmu_list):
    lanmu_data = []
    for lanmu in lanmu_list:
        lanmu_item = {
            'id': lanmu.id,
            'label': lanmu.name,
            'children': [],
            'article_num': len(lanmu.article_lanmu.all())
        }
        chidlen = lanmu.lanmu_children.all()
        if len(chidlen):
            chidlen_data = loopGetLanmu(chidlen)
            for c in chidlen_data:
                lanmu_item['children'].append(c)
        lanmu_data.append(lanmu_item)

    return lanmu_data


def loopSavelLanmu(tree_data, parent_id):
    parent_name = Lanmu.objects.filter(id=parent_id)
    if parent_name:
        for tree in tree_data:
            saved_lanmu = Lanmu.objects.filter(id=tree['id'])
            if saved_lanmu:
                saved_lanmu[0].belong = parent_name[0]
                saved_lanmu[0].save()
                if len(tree['children']) > 0:
                    loopSavelLanmu(tree['children'], saved_lanmu[0].id)
            else:
                new_lanmu = Lanmu(name=tree['label'], belong=parent_name[0])
                new_lanmu.save()
                if len(tree['children']) > 0:
                    loopSavelLanmu(tree['children'], new_lanmu.id)
    else:
        for tree in tree_data:
            saved_lanmu = Lanmu.objects.filter(id=tree['id'])
            if saved_lanmu:
                saved_lanmu[0].belong = None
                saved_lanmu[0].save()
                loopSavelLanmu(tree['children'], saved_lanmu[0].id)
            else:
                new_lanmu = Lanmu(name=tree['label'])
                new_lanmu.save()
                if len(tree['children']) > 0:
                    loopSavelLanmu(tree['children'], new_lanmu.id)
    return


##文章评论  api
@api_view(['GET', 'POST'])
def dwebPinglun(request):
    if request.method == "GET":
        article_id = request.GET['article_id']
        pagesize = request.GET['pagesize']
        page = request.GET['page']
        article = Article.objects.get(id=article_id)
        #反转列表

        pingluns = Pinglun.objects.filter(belong=article)[::-1]  
        ##获取一下该文章下 总评论的数量
        total = len(pingluns)
        paginator = Paginator(pingluns, pagesize)
        try:
            pingluns = paginator.page(page)
        except PageNotAnInteger:
            pingluns = paginator.page(1)
        except EmptyPage:
            pingluns = paginator.page(paginator)
        pinglun_data = []
        for pinglun in pingluns:
            pinglun_item = {
                "nickName": pinglun.belong_user.username,
                "text": pinglun.text
            }
            pinglun_data.append(pinglun_item)
        return Response({"data": pinglun_data, "total": total})

    if request.method == "POST":
        token = request.POST['token']
        permList = [
            'blog.view_article'   
            ]
        checkUser = userLoginAndPerm(token, permList)
        if checkUser != "perm_pass":
            return Response(checkUser)
        article_id = request.POST['article_id']
        text = request.POST['text']
    article = Article.objects.get(id=article_id)
    user = Token.objects.get(key=token).user

    new_pinglun = Pinglun(belong_user=user, belong=article, text=text)
    new_pinglun.save()
    return Response("ok")


@api_view(['POST'])
def userArticleInfo(request):
    token = request.POST['token'],
    user_token = Token.objects.filter(key=token[0])
    if len(user_token) == 0:
        return Response("nologin")
    article_id = request.POST['article_id']
    article = Article.objects.get(id=article_id)
    user = user_token[0].user

    ##是否更改  如果已经打赏 就是True, 否则就是false
    user_article_info = {
        "like": False,
        "favor": False,
        "dashang": False
    }

    ##点赞
    liked = Like.objects.filter(belong_user=user, belong=article)
    if liked:
        user_article_info["like"] = True,

    ##收藏
    favored = Favourite.objects.filter(belong_user=user, belong=article)
    if favored:
        user_article_info["favor"] = True,

        ##打赏
    order_list = PayOrder.objects.filter(belong_user=user, belong=article)
    for order in order_list:
        if order.status == True:
            user_article_info["dashang"] = True

    return Response(user_article_info)


@api_view(['POST'])
def articleLike(request):
    token = request.POST['token']
    user_token = Token.objects.filter(key=token)
    if len(user_token) == 0:
        return Response("nologin")

    users = user_token[0].user
    article_id = request.POST['article_id']
    article = Article.objects.get(id=article_id)
    liked = Like.objects.filter(belong=article, belong_user=users)

    if len(liked) > 0:
        liked[0].delete()
        return Response("ok")
    else:
        liked = Like(belong=article, belong_user=users)
        liked.save()
        return Response("ok")


@api_view(['POST'])
def articleFavor(request):
    token = request.POST['token']
    user_token = Token.objects.filter(key=token)
    if len(user_token) == 0:
        return Response("nologin")

    users = user_token[0].user
    article_id = request.POST['article_id']
    article = Article.objects.get(id=article_id)
    favored = Favourite.objects.filter(belong=article, belong_user=users)
    if len(favored) > 0:
        favored[0].delete()
        return Response("ok")
    else:
        favored = Favourite(belong=article, belong_user=users)
        favored.save()
        return Response("ok")


        
@api_view(['GET'])
def  get_article_id(request):
    hot_article = request.GET.get("hot_article")
    logger.info(f"{hot_article=}")
    if hot_article is not None:
        if hot_article == "true":
            hot_article = Article.objects.all().order_by('-view_count').first()
            serializer = ArticleListSerializer(hot_article)
            return Response({"msg":"success","data":serializer.data})
    else:
        id = Article.objects.all().last().id
    return Response({"id":id})



@api_view(['GET'])
def test_redis(request):
    redis_client.set("test","test")
    if redis_client.get("test") == "test":
        return Response("ok")
    else:
        return Response("error")

@api_view(['GET'])
def test_celery(request):
    job = group(process_file.s(i) for i in range(50))
    group_result = job.apply_async()  # 启动任务组
    group_result.save()
    group_result = GroupResult.restore(group_result.id)
    logger.info(f"{group_result.id=}")
    logger.info(f"{group_result}")
    if group_result is None:
        return Response({"msg":"error"})
    group_id = group_result.id        # 这是真正的任务组 ID
    logger.info(f"group_id:{group_id}") 
    redis_client.set(f"batch_job:{group_id}:total", 50)
    redis_client.set(f"batch_job:{group_id}:status", "STARTED")
    return Response({"msg":"success","data":group_id})



@api_view(['GET'])
def check_batch_status_api(request):
    group_id = request.GET.get("group_id")
    result = check_batch_status(group_id)
    return Response({"msg":"success","data":result})



