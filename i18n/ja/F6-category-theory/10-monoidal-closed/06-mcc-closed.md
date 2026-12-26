---
title: 終了したカテゴリー
---

$\mathsf{Set}$ では、マップ $X \times A \to B$ はマップ $X \to B^A$ (@prop:adj-exponential) と同じです。このセクションでは、モノイド範疇で同じプロパティを求めます。関手 $- \otimes A$ には右随伴項が必要です。

## 内部ホーム

::: definition def:mcc-closed (閉じたモノイダル圏)
各オブジェクト $A$ に対して関手 $- \otimes A \colon \mathcal{C} \to \mathcal{C}$ が右随伴 $[A, -]$ を持つ場合、モノイダル圏 $\mathcal{C}$ は **閉じたモノイダル圏** です。だから全単射がある
$$ \mathcal{C}(X \otimes A, Y) \cong \mathcal{C}(X, [A, Y]) , $$ {#eq:mcc-closed}
$X$ と $Y$ では自然です。オブジェクト $[A, Y]$ は、$A$ および $Y$ の **内部ホム** です。付属品の単位は評価$\operatorname{ev} \colon [A, Y] \otimes A \to Y$です。
:::

::: lean def:mcc-closed
:::

@thm:adj-unique により、右随伴物は一意の同型まで一意であるため、閉じていることはモノイダル圏の特性です。射 $u \colon A' \to A$ の場合、$\operatorname{ev} \circ (1_{[A, Y]} \otimes u) \colon [A, Y] \otimes A' \to Y$ の転置は射 $[A, Y] \to [A', Y]$ になります。したがって、内部ホムはホム関手と同様に関手 $\mathcal{C}^{\mathrm{op}} \times \mathcal{C} \to \mathcal{C}$ です。 Mathlib は、代わりに $A \otimes -$ の右随伴を要求します。対称モノイド カテゴリでは、編組によって一方の形式が別の形式に変わります。

::: theorem thm:mcc-vect-closed (ベクトル空間は閉じています)
$K$ をフィールドとします。モノイド カテゴリ $(\mathsf{Vect}_K, \otimes, K)$ は、線形マップの空間 $[V, W] = \operatorname{Hom}(V, W)$ および $\operatorname{ev}(f \otimes v) = f(v)$ とともに閉じられます。
:::

::: proof
テンソル積 (@thm:tp-universal) の普遍的性質により、線形マップ $U \otimes V \to W$ は、$h \mapsto (u, v) \mapsto h(u \otimes v)$ により、双線形マップ $\beta \colon U \times V \to W$ に対応します。各 $\beta(u, -)$ が線形であり、$u \mapsto \beta(u, -)$ が線形マップ $U \to \operatorname{Hom}(V, W)$ である場合、マップ $\beta$ はまさに双線形です。複合全単射は
$$ \varphi(h)(u)(v) = h(u \otimes v) . $$
線形マップ $a \colon U' \to U$ および $k \colon W \to W'$ の場合、$\varphi(k \circ h \circ (a \otimes 1_V))(u')(v)$ と $(k \circ \varphi(h)(a(u')))(v)$ は両方とも $k(h(a(u') \otimes v))$ と等しくなります。これは@eq:adj-naturalなので、$\varphi$は付属です。そのカウントは $\varphi^{-1}(1_{\operatorname{Hom}(V, W)})$、マップは $f \otimes v \mapsto f(v)$ です。
:::

::: lean thm:mcc-vect-closed
:::

同じ証明は、$\operatorname{Hom}(A, B)$ を持つアーベル群と可換リング上のモジュールに対して機能します。 @fig:mcc-evaluation は、$\mathbb{Q}^2$ に対する評価をマトリクスで示します。

::: figure fig:mcc-evaluation {fig=f6-mcc-evaluation width=0.95}
$\mathsf{Set}$ の指数オブジェクトと $\mathsf{Vect}_{\mathbb{Q}}$ の内部ホムの評価射。 (a) $Y = \{0, 1\}$ および $Z = \{0, 1\}$ のマップ $\operatorname{ev} \colon Z^Y \times Y \to Z$。行はマップ $g \colon Y \to Z$ で、ペア $(g(0), g(1))$ として記述され、列 $y$ のエントリは $\operatorname{ev}(g, y) = g(y)$ です。 (b) $2 \times 8$ 行列としての線形マップ $\operatorname{ev} \colon \operatorname{Hom}(\mathbb{Q}^2, \mathbb{Q}^2) \otimes \mathbb{Q}^2 \to \mathbb{Q}^2$。基底ベクトル $E_{ij} \otimes e_k$ は、$j = k$ の場合は $e_i$ に、それ以外の場合は $0$ に進みます。ここで、$E_{ij}$ は行列単位です。プログラムは、すべての整数行列 $A$ および $-2$ から $2$ までのエントリを持つベクトル $v$ について $\operatorname{ev}(A \otimes v) = A v$ をチェックします。すべての $16$ の $f = \operatorname{ev} \circ (\hat{f} \times 1_Y)$ が $f \colon Y \times Y \to Z$ にマップされていることを $\mathsf{Set}$ でチェックします。
:::

すべてのモノイダル圏が閉じているわけではありません。 $(\mathsf{Set}, +, \varnothing)$ では、関手 $- + A$ は左随伴であり、左随伴は初期オブジェクトなどのコリミット (@thm:adj-preserves-limits) を保持します。ただし、$A$ が空でない場合、$\varnothing + A \cong A$ は初期値ではありません。

最上位要素 $1$ とその要素 $a \wedge b$ を含む部分的に順序付けされたセットは、ポーズセット内ではすべてのダイアグラムが交換できるため、モノイド カテゴリです。すべての $a$ および $b$ に要素 $a \Rightarrow b$ がある場合、閉じられます。
$$ c \wedge a \le b \iff c \le (a \Rightarrow b) . $$
ポセットにも有限結合がある場合、それはヘイティング代数です。ブール代数では $a \Rightarrow b = \neg a \vee b$。空間の開集合は、$U \Rightarrow V$ が $(X \setminus U) \cup V$ の内部であるヘイティング代数を形成します。

## デカルト閉圏

$\mathsf{Set}$ およびヘイティング代数では、テンソル積が積です。この事件には独自の名前があります。

::: definition def:mcc-cartesian-closed (デカルト閉カテゴリー)
有限積を持つ圏 $\mathcal{C}$ は、各オブジェクト $A$ に対して関手 $- \times A$ が右随伴を持つ場合、**デカルト閉圏** です。オブジェクト $B$ の値 $B^A$ は **指数オブジェクト** であり、カウント単位は $\operatorname{ev} \colon B^A \times A \to B$ です。明示的に、射 $f \colon X \times A \to B$ ごとに射 $\hat{f} \colon X \to B^A$ が 1 つだけ存在します。
$$ \operatorname{ev} \circ (\hat{f} \times 1_A) = f . $$ {#eq:mcc-transpose}
:::

::: lean def:mcc-cartesian-closed
:::

明示的な形式は、付属語の汎用矢印形式 (@thm:adj-universal-arrows) の二重です。したがって、デカルト閉圏は、テンソル積が積である閉モノイダル圏です。

::: theorem thm:mcc-set-ccc (集合はデカルト閉集合である)
カテゴリ $\mathsf{Set}$ は閉じたデカルト座標であり、$B^A$ はすべてのマップ $A \to B$ および $\operatorname{ev}(g, a) = g(a)$ のセットです。
:::

::: proof
@prop:adj-exponential のパート 1 では、$f \mapsto \hat{f}$ による付加 $- \times A \dashv (-)^A$ が与えられます (ここで、$\hat{f}(x)(a) = f(x, a)$)。 @eq:adj-transpose によって、その単位は $1_{B^A}$ の転置、マップ $(g, a) \mapsto g(a)$ になります。
:::

::: lean thm:mcc-set-ccc
:::

@exr:mcc-prove-set-ccc は要素ごとに @eq:mcc-transpose をチェックします。コンピュータは有限集合のマップをその値のテーブルとして保存し、アルゴリズムは 2 つのテーブル間を行き来します。

::: algorithm alg:mcc-curry (カリー化とアンカリー化)
1. $f$ をマップ $X \times Y \to Z$ のテーブルとし、$x |Y| + y$ の位置に $f(x, y)$ を置きます。
2. $X$ の各 $x$
3. | $\hat{f}(x)$ をマップ $y \mapsto f(x, y)$ のコード $\sum_y f(x, y) |Z|^y$ とします。
4. $\hat{f}$を返します。逆の場合は、すべての $x$ および $y$ に対して $\operatorname{ev}(g(x), y)$ をリストします。
:::

::: lean alg:mcc-curry
:::

```go file=examples/F6/monoidal/monoidal.go region=curry
g := make([]int, nx)
for x := 0; x < nx; x++ {
    g[x] = Code(f[x*ny:(x+1)*ny], nz) // the map y ↦ f(x, y), as an element of Z^Y
}
```

コードは番号 $g(0) + g(1) |Z| + g(2) |Z|^2 + \dots$ なので、$Z^Y$ はセットの $\{0, \dots, |Z|^{|Y|} - 1\}$ です。テストでは、@fig:mcc-curry の $81$ マップ上で `Curry` が `Uncurry` の逆であることを確認します。

小カテゴリのカテゴリ $\mathsf{Cat}$ は閉デカルトです。指数関数 $\mathcal{B}^{\mathcal{A}}$ は関手 カテゴリ $[\mathcal{A}, \mathcal{B}]$ (@def:fnt-functor-category) であり、$\operatorname{ev}(F, a) = F(a)$ (@exr:mcc-cat-ccc) を伴います。

## プレシーブ

小さなカテゴリ $\mathcal{C}$ (@def:yon-presheaf) のプレシーブは 3 番目のインスタンスです。それらの積は各オブジェクトで計算されます (@thm:lim-pointwise)。指数関数 $G^F$ が存在するとします。米田補題(@thm:yon-lemma)と付属則により、
$$ G^F(c) \cong \operatorname{Nat}(y(c), G^F) \cong \operatorname{Nat}(y(c) \times F, G) . $$
ということで候補は1人だけ。

::: theorem thm:mcc-presheaf-ccc (プレシーブはデカルト閉です)
$\mathcal{C}$ を小さなカテゴリとします。 $\mathcal{C}$ のプリシーブのカテゴリは、$G^F(c) = \operatorname{Nat}(y(c) \times F, G)$ および $\operatorname{ev}_c(\theta, s) = \theta_c(1_c, s)$ と同様にデカルト閉です。射 $u \colon c' \to c$ は、$\theta \mapsto \theta \circ (y(u) \times 1_F)$ によって $G^F$ に作用します。
:::

::: proof
$x \in X(c)$ の場合、$\tilde{x} \colon y(c) \to X$ を $\tilde{x}_c(1_c) = x$ (@thm:yon-lemma) による自然な変換とします。 $h \colon X \times F \to G$ の場合は、$\hat{h}_c(x) = h \circ (\tilde{x} \times 1_F)$ とします。 $g \colon X \to G^F$ の場合は、$\check{g}_c(x, s) = g_c(x)_c(1_c, s)$ とします。米田補題および $\check{g} = \operatorname{ev} \circ (g \times 1_F)$ により、2 つのマップは互いに逆になります。 @exr:mcc-prove-presheaf が詳細を確認します。
:::

::: lean thm:mcc-presheaf-ccc
:::

1 つのオブジェクトと 1 つの射を持つ $\mathcal{C}$ の場合、これも $\mathsf{Set}$ になります。カテゴリとしてのグループ $H$ の場合、プリシーフはセット上の $H$ の正しいアクション $x \mapsto x h$ です。ルール $h \cdot x = x h^{-1}$ はそれを左アクションに変換するため、プレシーブは $H$ セットになります。 2 つの $H$ セットの指数は、それらの間のすべてのマップのセットであり、$h$ は、$x \mapsto h f(h^{-1} x)$ によるマップ $f$ に作用します。

## スペース

カテゴリ $\mathsf{Top}$ は閉じたデカルト座標ではありません。証明では、整数を 1 つのポイント $\ast$ に分解する商マップ $q \colon \mathbb{R} \to \mathbb{R}/\mathbb{Z}$ を使用します。包含$\mathbb{Z} \to \mathbb{R}$と定数マップ$0$(@ex:lim-coequalizers)のコイコライザーです。

::: proposition prop:mcc-top-not-ccc (Spaces are not cartesian closed) {lean="none: the proof that the product of the quotient map with the identity of the rationals is not a quotient map builds an explicit open set that is a union of fibres, which is long"}
$q \times 1_{\mathbb{Q}}$ は商マップではないため、関手 $- \times \mathbb{Q} \colon \mathsf{Top} \to \mathsf{Top}$ には右随伴項がありません。
:::

::: proof
左随伴は等化器を保持します (@thm:adj-preserves-limits)。したがって、$- \times \mathbb{Q}$ に右随伴がある場合、$q \times 1$ は $\mathsf{Top}$ の等化器となり、したがって @ex:lim-coequalizers による商マップになります。 $q \times 1$ のファイバーの結合であり、イメージが開いていない開集合 $U \subseteq \mathbb{R} \times \mathbb{Q}$ を見つけるだけで十分です。無理数である $n \ge 1$ を $c_n = \sqrt{2} / (2 n)$ とし、
$$ U_n = \{ (x, y) : |x - n| < 1/4 \text{ and } |x - n| < |y - c_n| \} , \qquad U = ((-\infty, 1/2) \times \mathbb{Q}) \cup \bigcup_{n \ge 1} U_n . $$
$y$ 有理数を持つ各 $(n, y)$ は、$y \ne c_n$ 以降、$U_n$ にあります。したがって、$U$ には $\mathbb{Z} \times \mathbb{Q}$ が含まれており、$U$ は繊維の結合です。厳密な不等式によって定義されるため、オープンです。

画像には$(\ast, 0)$が含まれています。開いている場合は、$V$ が開いているセット $V \times ((-\delta, \delta) \cap \mathbb{Q})$ と $\ast \in V$ が含まれます。次に、$q^{-1}(V)$ が開いており、各整数 $n$ が含まれているため、区間 $(n - \varepsilon_n, n + \varepsilon_n)$ が含まれています。 $c_n < \delta / 2$ を持つ $n$ を選択し、$\varepsilon_n$、$1/4$、および $\delta / 2$ より小さい $|y - c_n|$ を持つ有理 $y$ を選択します。 $x = n + |y - c_n|$を入れてください。

次に、$x \in q^{-1}(V)$と$|y| < \delta$なので、$(q(x), y)$が画像にあります。ただし、$x$ は整数ではないため、$(x, y)$ 自体は $U$ 内に存在する必要があります。 $|x - n| = |y - c_n|$以降、$U_n$にはありません。 $m \ne n$ の $U_m$ や、$x \in (n, n + 1/4)$ 以降の $(-\infty, 1/2) \times \mathbb{Q}$ にはありません。この矛盾は、画像が開いていないことを示しています。
:::

@fig:mcc-not-ccc は、4 つの整数に近い $U$ を描画します。

::: figure fig:mcc-not-ccc {fig=f6-mcc-not-ccc width=0.95}
商マップと $\mathbb{Q}$ の積は、概略的には商マップである必要はありません。 (a) 整数を 1 つの点 $\ast$ に折りたたむ商マップ $q \colon \mathbb{R} \to \mathbb{R}/\mathbb{Z}$。スペース $\mathbb{R}/\mathbb{Z}$ は、間隔 $[n, n + 1]$ ごとに 1 つずつある円の花束です。 (b) $n = 1, 2, 3, 4$ に対して描画された、$\mathbb{Z} \times \mathbb{Q}$ を含む $\mathbb{R} \times \mathbb{Q}$ の開集合 $U$。 $\{n\} \times \mathbb{Q}$ の近くで、集合 $U$ は、不合理な高さ $c_n$ で挟まれた $c_n = \sqrt{2}/(2n)$ を持つ領域 $|x - n| < |y - c_n|$ です。セット $U$ は $q \times 1$ のファイバーの結合ですが、そのイメージは $(\ast, 0)$ の近くで開いていません。各バンド $|y| < \delta$ には、$U$ の外側にある $(x, y)$ と $|y - c_n| \le |x - n| < 1/4$ の点が含まれています。プログラムは、サンプル高さで $U$ に $\{n\} \times \mathbb{Q}$ が含まれていることを正確な有理算術でチェックし、$k$ から $6$ までの $\delta = 1/2^k$ について $U$ の外側にそのような点を見つけます。
:::

G1 の指数法則により、一部のスペースには依然として指数関数が存在します。

::: proposition prop:mcc-exponential-law (局所的にコンパクトなスペースは指数関数的に計算できます)
$A$ を局所的にコンパクトなハウスドルフ空間とする。次に、$- \times A \colon \mathsf{Top} \to \mathsf{Top}$ には、コンパクトオープン トポロジを備えた右隣接 $C(A, -)$ があり、その単位が評価マップになります。
:::

::: proof
これは @prop:adj-exponential のパート 2 であり、G1、@thm:fsp-exponential-law に基づいています。カウントユニットは $(g, a)$ から $g(a)$ を送信し、G1、@thm:fsp-evaluation で連続します。
:::

::: lean prop:mcc-exponential-law
:::

空間のデカルト閉カテゴリを取得するために、トポロジストは、$\mathsf{Top}$ を、修正された積を使用してコンパクトに生成された @exr:lim-compactly-generated の空間に置き換えます。

## 製品は合計額を超えて分配されます

::: proposition prop:mcc-distributive (分配性)
$\mathcal{C}$ を有限余積を持つデカルト閉圏とする。この場合、$i_1 \times 1_C$ と $i_2 \times 1_C$ によって与えられる射 $(A \times C) + (B \times C) \to (A + B) \times C$ は同型射であり、$0 \times C$ は初期オブジェクトです。
:::

::: proof
関手 $- \times C$ は左共積であるため、余積と初期オブジェクト (@thm:adj-preserves-limits) を保持します。したがって、$(A + B) \times C$ と $i_1 \times 1_C$ および $i_2 \times 1_C$ は、$A \times C$ と $B \times C$ の共積になります。このステートメントの射は 2 つの余積を比較するため、同型です。
:::

::: lean prop:mcc-distributive
:::

オブジェクト $0$ がゼロのカテゴリでは、終端オブジェクトは $0$ であるため、$C \cong 0 \times C$ および $0 \times C$ が初期値になります。したがって、$\mathsf{Vect}_K$、$\mathsf{Ab}$、および $\mathsf{Grp}$ は閉じたデカルト座標ではありません。ベクトル空間は、$\otimes$ では閉じられていますが、製品 $\oplus$ では閉じられません。

::: check chk:mcc-closed
1. $h \colon K^2 \otimes K^2 \to K$ を $h(u \otimes v) = u_1 v_1 + u_2 v_2$ との線形マップとする。転置 $\varphi(h) \colon K^2 \to \operatorname{Hom}(K^2, K)$ を見つけます。
2. $f \colon \{0, 1, 2\} \times \{0, 1\} \to \{0, 1, 2\}$ を $f(x, a) = x + a \bmod 3$ とします。 $x$ ごとに $\hat{f}(x)$ をペアとして記述します。
3. $\mathbb{R}$ の開集合の Heyting 代数で、$U = (0, \infty)$ に対する $U \Rightarrow \varnothing$ を見つけ、その $U \cup (U \Rightarrow \varnothing) \ne \mathbb{R}$ を確認します。
:::
