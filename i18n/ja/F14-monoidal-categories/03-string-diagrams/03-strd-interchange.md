---
title: インターチェンジの動き
---

2 つの隣接するレイヤーはいつ交換できますか? @eq:strd-three-orders で見たように、ボックスにストランドがない場合、「ボックスが接触しないとき」は正確ではありません。そこで私たちは言葉に注目します。

$(u, f, y)$ と $(x, g, w)$ を 2 つの隣接するレイヤーとします。それらの間の単語は $u \, t(f) \, y = x \, s(g) \, w$ です。ピース $s(g)$ が $y$ 内にある場合、$g$ は $f$ の右側にあり、$f$ が作成するストランドをまったく使用しません。この場合、単語 $v$ の場合は $y = v \, s(g) \, w$ および $x = u \, t(f) \, v$ になります。

::: definition def:strd-interchange (インターチェンジの移動)
$f$ と $g$ をボックスとし、$u, v, w \in S^*$ とします。 **交換移動**により、隣接する 2 つのレイヤーが置き換えられます
$$ \bigl( u, f, v \, s(g) \, w \bigr) , \ \bigl( u \, t(f) \, v, g, w \bigr) \qquad \text{by} \qquad \bigl( u \, s(f) \, v, g, w \bigr) , \ \bigl( u, f, v \, t(g) \, w \bigr) $$ {#eq:strd-move}
または、最初のペアによる 2 番目のペア。他のすべてのレイヤーはそのまま残ります。有限の一連の移動が $d$ から $e$ に進む場合、2 つのダイアグラム $d, e \colon p \to q$ は *同等*、$d \sim e$ になります。
:::

どちらのペアも $u \, s(f) \, v \, s(g) \, w$ から $u \, t(f) \, v \, t(g) \, w$ につながるため、移動すると、同じソース、ターゲット、レイヤー数を持つダイアグラムが再び得られます。どちらのペアでも、$f$ は $g$ の左側にあり、最初のペアではそれが高くなります。

::: example ex:strd-cup (下にストランドのないボックス)
$f \colon a \to ()$ と $g \colon () \to b$、およびレイヤー $((), f, ())$、$((), g, ())$ を含むダイアグラム $a \to b$ を考えてみましょう。レイヤー間の単語は空です。このペアは、@eq:strd-move と $u = v = w = ()$ の最初の形式です。この移動により、$(a, g, ())$、$((), f, b)$ が得られ、ストランド $a$ の右側に $g$ が配置されます。

同じペアは 2 番目の形式でもあり、左側のボックスが $g$、右側のボックスが $f$ です。この動きにより、$((), g, a)$、$(b, f, ())$が得られ、$a$の左側に$g$が配置されます。他の動きは不可能なので、クラスには 3 つの図があります。 @eq:strd-three-ordersの3つの式です。
:::

## 2 つの図の交換

並んでいる図全体を交換することもできます。

::: lemma lem:strd-exchange (交換補題)
$d \colon p \to p'$ と $e \colon q \to q'$ を図とします。それから
$$ (p' \cdot e) \circ (d \cdot q) \ \sim \ (d \cdot q') \circ (p \cdot e) . $$
:::

::: proof
$d$ に $l_1, \dots, l_m$ というレイヤーがあり、その境界線に $p = p_0, p_1, \dots, p_m = p'$ という単語があるものとします。 $e$ に $q = q_0, \dots, q_n = q'$ という単語を含むレイヤー $k_1, \dots, k_n$ を持たせます。

*それぞれ 1 つのレイヤー。* $m = n = 1$ とし、$l_1 = (u, f, v')$ および $k_1 = (v'', g, w)$ とします。左側には $(u, f, v' \, v'' \, s(g) \, w)$ および $(u \, t(f) \, v' \, v'', g, w)$ というレイヤーがあります。これは、@eq:strd-move と $v = v' \, v''$ の最初のペアであり、2 番目のペアは右側です。したがって、単語の一部が空の場合でも、1 つの手で十分です。

*一般的に* @fig:strd-tensor のように、$0 \le i \le m$ と $0 \le j \le n$ の $(i, j)$ の位置に $p_i \, q_j$ という単語を入れます。 $l_i \cdot q_j$ レイヤーは $(i - 1, j)$ から $(i, j)$ につながり、$p_i \cdot k_j$ レイヤーは $(i, j - 1)$ から $(i, j)$ につながります。したがって、これらの手順による $(0, 0)$ から $(m, n)$ への各ルートは、図 $p \, q \to p' \, q'$ になります。最初のケースでは、1 つの小さな正方形の周りの 2 つのルートは 1 つの移動によって異なります。クレームの左側は、$d$ の $m$ ステップが最初のルートであり、右側は、$e$ の $n$ ステップが最初のルートです。 $mn$ の四角形を 1 つずつ通過することで、一方からもう一方へ進みます。 $m = 0$ または $n = 0$ の場合、両側は同じリストです。
:::

::: figure fig:strd-tensor {fig=f14-strd-tensor width=0.95}
3 層の図 $d$ と 2 層の図 $e$ の交換補題。各点は単語であり、各矢印はレイヤーです。上のルートは最初に $d$ を適用し、下のルートは最初に $e$ を適用します。 6 つのマスのそれぞれが 1 つの交換移動です。
:::

## 図のカテゴリ

$d$ と $e$ を並べて表示するには順序が必要なため、レイヤーのリストはモノイド カテゴリを形成しません。彼らが行う動きをモジュロします。

$\mathcal{D}(\Sigma)$ がオブジェクトとして $S$ 上の単語を持ち、射として $\sim$ の下にあるダイアグラムのクラスを持つようにします。図 $d \colon p \to p'$ および $e \colon q \to q'$ の場合、次のように設定します。
$$ p \otimes q = p \, q , \qquad d \otimes e = (p' \cdot e) \circ (d \cdot q) . $$ {#eq:strd-tensor}
したがって、$d$ のレイヤーが最初に来て、次に $e$ のレイヤーが来ます。単位は空のワード $()$ です。単層 $((), f, ())$ の図 $s(f) \to t(f)$ に対しても $f$ と書きます。

普遍的な性質のために、$\mathcal{C}$ を厳密なモノイド範疇とします。 $\mathcal{C}$ の $\Sigma$ の *代入* $X$ は、各文字 $a$ のオブジェクト $X_a$ と、各ボックス $f$ の射 $X_f \colon s(f)(X) \to t(f)(X)$ です。ここでは、$p(X) = X_{a_1} \otimes \dots \otimes X_{a_n}$ という単語が $p = a_1 \cdots a_n$ であり、$()(X) = I$ です。

::: theorem thm:strd-free (無料の厳密なモノイダル カテゴリを形成する図)
$\Sigma$ をモノイド署名とします。

1. @eq:strd-tensor の場合、$\mathcal{D}(\Sigma)$ は厳密なモノイド カテゴリです。
2. $\mathcal{C}$ を厳密なモノイダル圏とし、$X$ を $\mathcal{C}$ 内の $\Sigma$ の代入とする。次に、各文字 $a$ を $X_a$ に送信し、各ボックス $f$ を $X_f$ に送信する厳密なモノイド 関手 $\mathcal{D}(\Sigma) \to \mathcal{C}$ が 1 つだけ存在します。
:::

::: proof
すべての操作が移動を尊重し、次に公理を尊重していることを確認します。普遍的なプロパティの場合、各レイヤーに値を与え、$\mathcal{C}$ の交換則を使用します。

*操作はクラスで定義されます。* $d$ または $e$ 内の移動は、$e \circ d$ 内の移動となります。操作 $x \cdot (-) \cdot y$ は、ワード $u, v, w$ の @eq:strd-move の 2 つのペアを $x \, u, v, w \, y$ の 2 つのペアに送信します。したがって、$\sim$ が尊重され、同じことが $\otimes$ にも当てはまります。

*カテゴリと関手。* 合成はリストの結合であるため結合的であり、リスト $1_p$ は同一性です。製品 $1_p \otimes 1_q$ にはレイヤーがないため、$1_{pq}$ になります。 $d \colon p \to p'$、$d' \colon p' \to p''$、$e \colon q \to q'$、$e' \colon q' \to q''$とします。それから
$$ (d' \otimes e') \circ (d \otimes e) = (p'' \cdot e') \circ (d' \cdot q') \circ (p' \cdot e) \circ (d \cdot q) \sim (p'' \cdot e') \circ (p'' \cdot e) \circ (d' \cdot q) \circ (d \cdot q) , $$
@lem:strd-exchange による、$d'$ および $e$ 用。最後の図は $(p'' \cdot (e' \circ e)) \circ ((d' \circ d) \cdot q) = (d' \circ d) \otimes (e' \circ e)$ です。したがって、$\otimes$ は関手です。

*厳格さ* $(p \, q) \, r = p \, (q \, r)$ と $() \, p = p = p \, ()$ という言葉について。 $h \colon r \to r'$ を 3 番目の図とする。次に、$(d \otimes e) \otimes h$ と $d \otimes (e \otimes h)$ は両方ともリスト $(p' \, q' \cdot h) \circ (p' \cdot e \cdot r) \circ (d \cdot q \, r)$ と $1_{()} \otimes d = d = d \otimes 1_{()}$ のリストになります。したがって、アイデンティティは $\alpha$、$\lambda$、$\rho$ の場所にある自然な地図であり、五角形と三角形が交替します。これはパート 1 を証明します。

*存在。* 単語 $p$ を $p(X)$ に、層 $(u, f, v)$ を射 $1_{u(X)} \otimes X_f \otimes 1_{v(X)}$ に、ダイアグラムをその層の値の合成に、そして $1_p$ を恒等に送信します。 $1_{u(X)}$の場合は$1_u$と書きます。 $\mathcal{C}$ の交換法則により、@eq:strd-move の両方のペアの値は次のとおりです。
$$ 1_u \otimes X_f \otimes 1_v \otimes X_g \otimes 1_w . $$ {#eq:strd-両方}
この法則はすべてのオブジェクトに適用されるため、ソースまたはターゲットが $I$ である場合もカバーされます。したがって、等価な図は同じ値を持ち、関手 $D \colon \mathcal{D}(\Sigma) \to \mathcal{C}$ が得られます。定義上、$D(p \otimes q) = D(p) \otimes D(q)$。 $1_x \otimes (-) \otimes 1_y$ は関手なので、$D(x \cdot d \cdot y) = 1_x \otimes D(d) \otimes 1_y$。それで
$$ D(d \otimes e) = \bigl( 1_{p'} \otimes D(e) \bigr) \circ \bigl( D(d) \otimes 1_q \bigr) = D(d) \otimes D(e) , $$
$D$ は厳密なモノイドです。

*一意性* 厳密なモノイド関手 $D$ には $D(()) = I$ と $D(p \otimes q) = D(p) \otimes D(q)$ があるため、オブジェクト $X_a$ が単語上でそれを決定します。 @eq:strd-tensor により、層 $(u, f, v)$ は $\mathcal{D}(\Sigma)$ の射 $1_u \otimes f \otimes 1_v$ になります。したがって、その値は $1_u \otimes X_f \otimes 1_v$ でなければなりません。各図はレイヤーの複合体であるため、$D$ はすべての射に関して決定されます。
:::

第 2 章の表記 $v(X)$ のように、図の値 $D(d)$ を $d(X)$ と書きます。

定理がこの手を選択する理由です。交換が少ない場合、たとえば空のミドルワード $v$ を使用しない場合、積 $\otimes$ は関手ではありません。さらに多くの場合、一部の割り当てには 1 つのクラスに対して 2 つの値があります。

::: check chk:strd-interchange
1. $f \colon a \to a$ と $g \colon b \to b$ を考えてみましょう。各ボックスが 1 回出現する 2 つの図 $a \, b \to a \, b$ を書き、それらの間の動きの単語 $u, v, w$ を与えます。
2. @ex:strd-cup のレイヤー $((), g, a)$ と $(b, f, ())$ は 2 つの方法で交換できますか?
3. $(p' \cdot e) \circ (d \cdot q)$ の層は、$d$ が 4 層、$e$ が 5 層です。 @lem:strd-exchange の証明には何手かかりますか?
:::
