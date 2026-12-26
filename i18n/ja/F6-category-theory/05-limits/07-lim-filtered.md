---
title: フィルタリングされた限界
---

セットのチェーンの限界はその和集合であり、和集合の各要素はチェーンの 1 つのセット内にあります。 2 つの要素は、後の段階で等しくなった場合には等しくなります。このセクションでは、集合のすべての極限がこの単純な形式を持つ形状を見つけます。これらの形状の場合、コリミットは有限の限度と交換できるため、そのような形状に沿ったグループのコリミットは基礎となるセットのコリミットになります。

## フィルタリングされたカテゴリ

[[directed-set|directed set]] には、その要素のいずれか 2 つに上限があります。フィルタリングされたカテゴリはオブジェクトに対して同じことを要求し、また 2 つの平行射が後で等しくなることも要求します。

::: definition def:lim-filtered (フィルタリングされたカテゴリとフィルタリングされたコリミット)
カテゴリ $J$ は、次の 3 つの条件が満たされる場合に **フィルタされたカテゴリ** になります。

1. $J$ には少なくとも 1 つのオブジェクトがあります。
2. オブジェクト $i$ および $j$ には、オブジェクト $k$ と射 $i \to k$ および $j \to k$ があります。
3. 並列射 $u, v \colon i \to j$ には、$w \circ u = w \circ v$ を伴う射 $w \colon j \to k$ があります。

**フィルタリングされたコリミット**は、$J$ が小さくフィルタリングされたダイアグラム $D \colon J \to \mathcal{C}$ のコリミットです。
:::

::: lean def:lim-filtered
:::

3 種類のカテゴリがフィルタリングされます。

1. ディレクテッドセット、予約注文として。予約注文には射 $i \to j$ が 1 つしかないため、条件 3 は $w = 1_j$ に当てはまります。チェーン $\mathbb{N}$ は一例です。
2. 終端オブジェクト $1$ を持つカテゴリ。並列 $u, v \colon i \to j$ の場合、射 $i \to 1$ が 1 つだけあるため、射 $j \to 1$ を持つ $u$ と $v$ の合成は等しくなります。
3. 空間内の点 $a$ の開いた近傍のポセットの反対。 2 つの近傍 $U$ および $V$ には、逆の順序の上限である近傍 $U \cap V$ が含まれています。

条件 2 が失敗するため、2 つのオブジェクトを含む不連続カテゴリはフィルタリングされません。並列ペアはフィルタリングされません。その 2 つの射 $u, v \colon 0 \to 1$ は異なり、$1$ のうちの唯一の射は $1_1$ です。 $w g = w$ は $g \ne e$ に対して失敗するため、グループ $G \ne \{e\}$ のカテゴリ $\mathsf{B}G$ もフィルタリングされません。したがって、余積と等化器の形状はフィルターされません。

3 つの条件により、$J$ の有限部分上にココネが得られます。有限のカテゴリには、有限の数のオブジェクトと射が含まれます。

::: lemma lem:lim-finite-cocone (フィルターされたカテゴリ内の有限図)
$J$ をフィルタリングし、$F \colon K \to J$ を $K$ 有限の図とします。次に、$F$にはココネがあります。
:::

::: proof
条件 1 と 2 および $K$ のオブジェクトの数に関する帰納法により、$K$ のすべてのオブジェクト $k$ に対して、オブジェクト $j_0$ と射 $a_k \colon F(k) \to j_0$ が存在します。ココネ条件が失敗する可能性があります。 $K$ の各射 $e \colon k \to k'$ について、$F(k)$ から $j_0$ までの射 $a_{k'} \circ F(e)$ と $a_k$ は平行です。条件 3 では、$w_e \colon j_0 \to j_e$ と $w_e \circ a_{k'} \circ F(e) = w_e \circ a_k$ が与えられます。

再び条件 2 により、すべての $j_e$ は 1 つのオブジェクト $j_1$ に対して射 $b_e \colon j_e \to j_1$ を持ちます。合成 $b_e \circ w_e \colon j_0 \to j_1$ は並列であり、条件 3 を有限回多く使用すると、すべての $c \circ b_e \circ w_e$ が 1 つの射 $w$ に等しい $c \colon j_1 \to j_2$ が得られます。次に、射 $w \circ a_k$ は、頂点 $j_2$ を持つ円錐を形成します。各 $e \colon k \to k'$ について、
$$ w \circ a_{k'} \circ F(e) = c \circ b_e \circ w_e \circ a_{k'} \circ F(e) = c \circ b_e \circ w_e \circ a_k = w \circ a_k . $$
:::

::: lean lem:lim-finite-cocone
:::

## フィルタリングされた集合の限界

@prop:lim-set の限界では、関係 $\sim$ が生成され、長い一連のステップを通じて 2 つの要素が等しくなります。フィルタリングされた形状の場合は 1 ステップで十分です。

::: proposition prop:lim-filtered-set (フィルタリングされた集合の限界)
$J$ を小さくフィルター処理したものとし、$D \colon J \to \mathsf{Set}$ を図とします。素和集合 $\coprod_i D(i)$ 上で、$D(u)(x) = D(v)(y)$ との射 $u \colon i \to k$ と $v \colon j \to k$ があるときは、$(i, x) \approx (j, y)$ とします。すると、$\approx$は@prop:lim-setの同値関係$\sim$となります。したがって、$D$ のコリミットは $\coprod_i D(i) / {\approx}$ です。コリミットの各要素は、一部の $i$ および $x$ では $s_i(x)$ であり、一部の $w \colon i \to k$ では $D(w)(x) = D(w)(x')$ の場合は $s_i(x) = s_i(x')$ になります。
:::

::: proof
関係 $\approx$ は、$u = v = 1_i$ と帰納的であり、対称的です。推移性については、$u \colon i \to k$ および $v \colon j \to k$ による $(i, x) \approx (j, y)$、および $v' \colon j \to k'$ および $w' \colon l \to k'$ による $(j, y) \approx (l, z)$ とします。条件 2 では、$a \colon k \to m$ および $b \colon k' \to m$ が得られます。 $j$ から $m$ までの射 $a \circ v$ と $b \circ v'$ は並列であるため、条件 3 は $c \circ a \circ v = c \circ b \circ v'$ を含む $c \colon m \to n$ を与えます。それから
$$ D(c a u)(x) = D(c a v)(y) = D(c b v')(y) = D(c b w')(z) , $$
だから$(i, x) \approx (l, z)$。

リレーション $\approx$ には、$\sim$ の生成ペアが含まれます。$u \colon i \to j$ の場合は、$u$ と $1_j$ を取得します。 $u$と$v$で$(i, x) \approx (j, y)$なら、$(i, x) \sim (k, D(u)(x)) = (k, D(v)(y)) \sim (j, y)$。したがって、$\approx$ は、生成ペアを含む最小の同値関係 ($\sim$) です。

最後のクレームについては、$u, v \colon i \to k$ と $D(u)(x) = D(v)(x')$ による $s_i(x) = s_i(x')$ とします。条件 3 では、$c$ と $c \circ u = c \circ v$ が与えられ、$w = c \circ u$ は機能します。逆は、$\approx$ の定義から明らかです。
:::

::: lean prop:lim-filtered-set
:::

@fig:lim-filtered は、結合が $\mathbb{Q}$ であるグループのチェーンの最初の行を描画します。

::: figure fig:lim-filtered {fig=f6-lim-filtered width=0.8}
グループ $\frac{1}{n!} \mathbb{Z}$ のチェーンとその結合 $\mathbb{Q}$。 4 つの行は、$n = 1, 2, 3, 4$ の場合、区間 $[0, 1]$ 内の $\frac{1}{n!} \mathbb{Z}$ の点 $0, 1/n!, \dots, 1$ を示します。各行は次の行に含まれており、チェーンの結合は $\mathbb{Q}$ になります。プログラムは、$n \le 6$ の $\frac{1}{n!} \mathbb{Z} \subseteq \frac{1}{(n+1)!} \mathbb{Z}$ と、$1 \le q \le 30$ を含む各分数 $p/q$ が $\frac{1}{q!} \mathbb{Z}$ に存在することをチェックします。 Union-find によって行の有限セットのチェーンのコリミットを計算し、最後の行の $25$ 点を見つけます。
:::

1. *根拠。* $\frac{1}{n!} = \frac{n+1}{(n+1)!}$ 以来、グループ $\frac{1}{n!} \mathbb{Z}$ はチェーンを形成します。 $q$ は $q!$ を割るので、$p/q$ と $q \ge 1$ の各分数は $\frac{1}{q!} \mathbb{Z}$ にあります。したがって、$\mathsf{Set}$ のチェーンの限界は $\mathbb{Q}$ です。 $\mathsf{Ab}$ のコリミットでもあります。和集合の 2 つの要素はチェーンの 1 つのグループに存在するため、それらの和はそこで定義され、準同型写像のココネは和集合に準同型写像を与えます。
2. *Prüfer グループ。* 素数 $p$ を修正し、マップ $\mathbb{Z}/p^n \to \mathbb{Z}/p^{n+1}$、$x \mapsto p x$ を持つ $D(n) = \mathbb{Z}/p^n$ とします。マップ $x \mapsto x / p^n$ は、$\mathbb{Q}/\mathbb{Z}$ のサブグループ $\frac{1}{p^n} \mathbb{Z} / \mathbb{Z}$ を持つ $\mathbb{Z}/p^n$ を識別します。これらのマップでは、$x / p^n = p x / p^{n+1}$ 以降、$x \mapsto p x$ が包含されます。したがって、コリミットは、Prüfer グループである $\mathbb{Z}[1/p] / \mathbb{Z}$ 組合です。それは無限であり、その各要素の次数は $p$ です。
3. *細菌* $a$ を空間 $X$ の点とする。制限付きのルール $U \mapsto C(U, \mathbb{R})$ は、$a$ のオープン近傍のポーズの反対側の図です。 @prop:lim-filtered-set により、その限界は $a$ でのジャームのセットです。2 つの関数は、$a$ の小さな近傍で一致する場合、同じジャームを持ちます。ここではマップは単射的ではないため、コリミットは和集合ではありません。第 12 章では、このコリミットをストークと呼んでいます。

## フィルタリングされたコリミットは有限の制限で交換されます

$D \colon J \times K \to \mathsf{Set}$ を関数とします。 $D(u, 1_k)$ の場合は $D(u, k)$、$D(1_j, e)$ の場合は $D(j, e)$ と書き込みます。各 $k$ については $C(k) = \operatorname{colim}_j D(j, k)$ とし、$y \in D(j, k)$ のクラスについては $[j, y]$ と書き込みます。 $\lim_k D(j, k)$ から $\lim_k C(k)$ へのマップ $(x_k)_k \mapsto ([j, x_k])_k$ は、$j$ でココネを形成します。そこで彼らは地図を渡します
$$ \varphi \colon \operatorname{colim}_j \lim_k D(j, k) \to \lim_k \operatorname{colim}_j D(j, k) . $$

::: theorem thm:lim-filtered-commute (フィルタリングされたコリミットは有限の制限で交換されます)
$J$ を小さくフィルター処理したもの、$K$ を有限値、$D \colon J \times K \to \mathsf{Set}$ を関手とする。この場合、マップ $\varphi$ は全単射です。
:::

::: proof
@prop:lim-filtered-setとは、$\varphi$のソースの要素は、$D(j, -)$、$\varphi([j, x]) = ([j, x_k])_k$の互換ファミリ$x = (x_k)$のクラス$[j, x]$である。 $C(k)$ の $[j, y] = [j, y']$ を持つ $J$ の 2 つの射 $u$ および $v$ は、@prop:lim-filtered-set の最後のクレームによって、$D(w, k)(y) = D(w, k)(y')$ を持つ 1 つの射 $w \colon j \to m$ に置き換えることができます。

*主観的* $(c_k) \in \lim_k C(k)$ とし、$c_k = [j_k, y_k]$ とします。 $K$ には有限の数のオブジェクトがあるため、条件 1 と 2 により、射 $a_k \colon j_k \to j$ を持つオブジェクト $j$ が得られます。 $y_k$ を同じクラスの $D(a_k, k)(y_k)$ に置き換えます。つまり、すべての $k$ に対して 1 つの $j$ を備えた $c_k = [j, y_k]$ になります。 $K$の各射$e \colon k \to k'$に対し、互換性は$C(k')$は$[j, D(j, e)(y_k)] = [j, y_{k'}]$となります。つまり、$w_e \colon j \to j_e$があります
$$ D(w_e, k')(D(j, e)(y_k)) = D(w_e, k')(y_{k'}) . $$
射 $w_e$ は、$J$ の有限図を形成します。 @lem:lim-finite-cocone によって、頂点 $j^\ast$、射 $b \colon j \to j^\ast$、および $b_e \circ w_e = b$ との射 $b_e \colon j_e \to j^\ast$ を持つココネがあります。次に、$e$ ごとに $D(b, k')(D(j, e)(y_k)) = D(b, k')(y_{k'})$ になります。 $z_k = D(b, k)(y_k)$にしましょう。 $D$ は $J \times K$、$D(j^\ast, e) \circ D(b, k) = D(b, k') \circ D(j, e)$ の関手であるため。それで
$$ D(j^\ast, e)(z_k) = D(b, k')(D(j, e)(y_k)) = D(b, k')(y_{k'}) = z_{k'} , $$
$z = (z_k)$ は $D(j^\ast, -)$ の互換性のあるファミリです。画像は$\varphi([j^\ast, z]) = ([j^\ast, z_k])_k = (c_k)$です。

*単射。* $[j, x]$ と $[j', x']$ に同じイメージを持たせます。条件 2 により、両方を 1 つのオブジェクトに移動できるので、$j = j'$ にします。各オブジェクト $k$、$C(k)$ の $[j, x_k] = [j, x'_k]$ については、$D(w_k, k)(x_k) = D(w_k, k)(x'_k)$ を含む $w_k \colon j \to m_k$ があります。 @lem:lim-finite-cocone により、$w_k$ の有限図にはココネがあり、各 $w_k$ を因数分解する射 $b \colon j \to m$ が含まれます。次に、すべての $k$ に対して $D(b, k)(x_k) = D(b, k)(x'_k)$。したがって、$\lim_k D(m, k)$の$x$のイメージと$x'$のイメージは等しく、$[j, x] = [j, x']$になります。
:::

::: lean thm:lim-filtered-commute
:::

2 つの仮説が必要です。 2 つの例はこれを示し、3 番目の例は定理が機能していることを示しています。

1. *無限の制限。* $J = \mathbb{N}$ とし、$K$ を $\mathbb{N}$ 上の離散カテゴリとし、$k < n$ については $D(n, k) = \{\ast\}$、$k \ge n$ については $D(n, k) = \varnothing$ とし、可能なマップのみを指定します。 $\operatorname{colim}_n D(n, k)$ はそれぞれ点なので、$\varphi$ の右側が点になります。各積 $\prod_k D(n, k)$ は、その因子 $D(n, n)$ が空であるため、空です。したがって左側は空いています。
2. *余積。* $J$ をフィルターされていない 2 つのオブジェクトを含む離散カテゴリとし、$K$ を 2 つのオブジェクトを含む離散カテゴリとします。関手 $D$ は、$A(j) = D(j, 0)$ と $B(j) = D(j, 1)$ の 4 つの集合です。 $A = (1, 3)$ および $B = (2, 4)$ の場合、積の限界は $1 \cdot 2 + 3 \cdot 4 = 14$ 要素です。コリミットの積には $4 \cdot 6 = 24$ 要素があります。
3. *チェーン。* フィルターされたカテゴリであるチェーン $0 \to 1 \to 2$ の場合、$A$ を $\{0\} \subseteq \{0, 1\} \subseteq \{0, 1, 2\}$ の包含とし、$B$ をサイズ $2, 3, 4$ のセットの包含とします。定理が示すように、$A \times B$ の極限には $12 = 3 \cdot 4$ 要素があります。

パッケージ `finlim` のテスト `TestFilteredCommutes` は、`Colimit` を使用して最後の 2 つの例を計算し、$14$、$24$、および $12$ を見つけます。

定理は有理数の例を説明します。群 $G$ の群法則は写像 $G \times G \to G$ であり、2 つの物体上で離散的な $K$ の定理は $\operatorname{colim}_j (G_j \times G_j)$ が $(\operatorname{colim}_j G_j) \times (\operatorname{colim}_j G_j)$ であることを示します。したがって、フィルタリングされた群図の群法則は、集合の極限に関する群法則を与えます。このように、忘却関手 $\mathsf{Grp} \to \mathsf{Set}$ はフィルター処理された限界を保存しますが、余積 (@sec:lim-preservation) は保存しません。リングとモジュールについても同様です。

::: check chk:lim-filtered
1. $a \le c$ および $b \le c$ を含むポーズセット $\{a, b, c\}$ はフィルターされたカテゴリですか? $a$と$b$の間に関係のないポーズセット$\{a, b\}$はフィルタリングされていますか?
2. $D \colon \mathbb{N} \to \mathsf{Ab}$ が各 $n$ を $\mathbb{Z}$ に送信し、各射 $n \to n + 1$ を $2$ の乗算に送信します。コリミット内の $(n, x)$ のクラスが $(n + 1, 2x)$ のクラスと等しいこと、および $[(n, x)] \mapsto x / 2^n$ がコリミットから $\mathbb{Z}[1/2]$ への全単射であることを示します。
3. Prüfer 群 $\operatorname{colim}_n \mathbb{Z}/2^n$ で、$3 \in \mathbb{Z}/8$ のクラスの次数を見つけます。
:::
