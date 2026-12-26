---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:strd-diagrams
1. レイヤーは $((), i, a)$ と $((), m, ())$ です。単語は $a$、次に $a \, a$、次に $a$ です。
2. 最初のレイヤーにはソース $a \, a \, a \, a$ があります。単語は $a^4$、$a^3$、$a^2$、$a$ であるため、ソースは $a^4$、ターゲットは $a$ になります。
3. 3 番目のリストでは、$k$ が 2 番目のレイヤーであり、$f$ が最後のレイヤーであるため、$k$ は $f$ よりも上位にあります。最初の 2 つのリストでは、$f$ が上位にあります。
:::

::: answer chk:strd-interchange
1. 図は$((), f, b), (a, g, ())$と$(a, g, ()), ((), f, b)$です。移動には$u = v = w = ()$があります。
2. いいえ。レイヤー間の単語は $b \, a$ で、$t(g) = b$ と $s(f) = a$ です。左側のボックスが $g$ である移動の最初の形式のみが適用されます。 $((), f, ())$、$((), g, ())$を返します。
3. $4 \cdot 5 = 20$の技を使用します。
:::

::: answer chk:strd-value
1. 選択肢の 1 つは $X_m \circ (1 \otimes X_i) \circ \rho^{-1} \colon X_a \to X_a \otimes I \to X_a \otimes X_a \to X_a$ です。 $\rho^{-1}$が含まれています。
2. はい: $X_f = 1$ を入力してください。移動によってレイヤーの数が維持され、2 つの図には 2 つのレイヤーと 1 つのレイヤーがあるため、これは続きません。
3. 証明にはカテゴリ $\mathcal{D}(\Sigma)$ のみが必要ですが、これは厳密です。仮説内のカテゴリが少なくなると、必然的により多くのことがわかります。
:::

::: answer chk:strd-calculus
1. 最初のルールには、3 つの葉を持つ 2 本の木があります。他の 2 つは、$i$ で始まり、左または右からストランド $a$ に結合するストランドを持っています。右側は 1 本の真っ直ぐなストランドです。
2. 左側のストランドには 2 つのボックス $z$ があり、ルールによってそれらが 1 つに置き換えられます。したがって、コンポジットは $z \otimes z$ です。
3. 鏡像、そして半回転した絵。画像自体と逆さまの画像では、左側にスカラーがあります。
:::

::: answer chk:strd-decide
1. 列には 2、1、1 のボックスがあるため、$4!/2! = 12$ の図が表示されます。
2. 隣接するペアのそれぞれを交換できるため、クラスには $3! = 6$ ダイアグラムがあり、次数ごとに 1 つずつ存在します。パート 2 は単語が空であるため適用されません。
:::

::: answer chk:strd-functors
1. $R$ と $L$ の間には $\mathcal{D}$ があり、その外側には $\mathcal{C}$ があります。
2. 写真には上に $L \, R$ のストランドがあり、それらの間に $\eta$ の円弧が開いています。共結合法則 $(\delta L R) \circ \delta = (L R \delta) \circ \delta$ は、$\eta$ の 2 つのコピーの 1 つの交換手です。
:::

## 演習

::: solution exr:strd-layers
$m \circ (m \otimes 1)$ には $((), m, a)$、$((), m, ())$ というレイヤーがあります。式 $m \circ (i \otimes m)$ には、レイヤー $((), i, a \, a)$、$(a, m, ())$、$((), m, ())$ があります。式 $(m \otimes 1) \circ (1 \otimes i \otimes 1)$ には、レイヤー $(a, i, a)$、$((), m, a)$ があります。 2 番目のみ別のリストがあります: $i$ と最初の $m$ は交換でき、これにより $((), m, ())$、$((), i, a)$、$((), m, ())$ が得られます。他の 2 つでは、2 番目のボックスは最初のボックスのストランドを使用します。
:::

::: solution exr:strd-formula
1. 単語は $a$、$b \, b$、$b$、$a$ です。式は$h \circ (g \otimes 1) \circ f$です。
2. 単語は $a \, a$、$a \, b \, b$、$b \, b \, b \, b$、$b \, b \, b$ です。式は$(1 \otimes g \otimes 1 \otimes 1) \circ (f \otimes f)$です。
3. 単語は $b \, b$、$a \, b$、$a$、$b \, b$ です。式は$f \circ (h \otimes g)$です。
:::

::: solution exr:strd-orders
1. $5!/(2! \, 3!) = 10$: LLRRR、LRLRR、LRRLR、LRRRL、RLLRR、RLRLR、RLRRL、RRLLR、RRLRL、RRRLLがあります。
2. $4!/(1! \, 1! \, 2!) = 12$があります。
:::

::: solution exr:strd-equal
1と2は$u = v = w = ()$で1手で同等です。また、5 と 6 は同等です。5 では、$e$ のターゲットは空で、$u = v = w = ()$ で移動すると、$(a, f, ())$、$((), e, a)$ になります。他にペアはありません。図 1 ～ 4 にはターゲット $a \, a$ があり、図 5 と 6 にはターゲット $a$ があります。これら 2 つは他に移動がないため、クラス 1 は $\{1, 2\}$ です。 3 のクラスには 3 と $(a, f, ()), ((), g, a)$ があります。図4には動きはありません。
:::

::: solution exr:strd-floating
1. これは、図 $s \colon () \to ()$ および $f \colon p \to q$ の @lem:strd-exchange: $(1_{()} \cdot f) \circ (s \cdot p) \sim (s \cdot q) \circ f$ です。右側の $s$ を $f$ と $s$ に適用します。
2. どちらの図もレイヤーが 1 つあるため、動きはありません。レイヤー $((), s, a)$ と $(a, s, ())$ は異なります。
3. $q = ()$ の場合は $s \cdot q = s = q \cdot s$ となり、両側が同じリストになります。 $p = ()$ の場合、パート 1 では $(s \cdot q) \circ f \sim f \circ s$ が与えられ、右側に $s$ があると $(q \cdot s) \circ f \sim f \circ s$ になります。したがって、スカラーは、その上にストランドがないボックスの周りを回ることができます。
:::

::: solution exr:strd-subsets
1. @eq:strd-move には、$s(f) = s(g) = ()$ と $t(f) = t(g) = a$ があります。 $u = a^j$ および $v = a^l$ では、番号 $(j, j + 1 + l)$ は $(j + l, j)$ に置き換えられます。したがって、ルールは $j' > j$ の $(j, j') \leftrightarrow (j' - 1, j)$ です。
2. 2 つの隣接 $(x, y)$ に $x \ge y$ がある場合、ルールによりそれらが $(y, x + 1)$ に置き換えられ、これらは増加しています。すべての数値の合計は 1 ずつ増加します。数値は最大 $n - 1$ であるため、合計は制限され、プロセスは終了します。最後にすべての近隣が増加します。
3. 番号が増加する $j_1 < \dots < j_{n - m}$ を持つ図 $a^m \to a^n$ は、$n - m$ 要素を持つ $\{0, \dots, n - 1\}$ のサブセットに属します。後の各ボックスは前のボックスの右側にあるため、$j_1, \dots, j_{n - m}$ はターゲット内の新しいストランドの場所であり、0 から数えられます。各サブセットが発生します。$j_i \le n - 1 - (n - m - i) = m + i - 1$ があり、これは $i$ レイヤーの上のストランドの数です。したがって、最大でも $\binom{n}{n - m} = \binom{n}{m}$ クラスが存在します。 2 つの異なるサブセットは異なるクラスを与えます。このために、オブジェクト $0, 1, 2, \dots$ と厳密に増加するマップ $\{1, \dots, m\} \to \{1, \dots, n\}$ を射として持つカテゴリを取得し、積としてマップを並べて使用します。厳しいですね。割り当て $X_a = 1$ は、$X_i$ と空のマップ $\emptyset \to \{1\}$ を使用して、イメージが古いストランドのセットである図をマップに送信します。これは、1 から桁を数えると、サブセットの補数になります。
:::

::: solution exr:strd-discrete
1. ボックスがないとレイヤーがないため、各図は $1_p$ になります。オブジェクトは単語 $a^n$ で、$\mathcal{D}(\Sigma)$ は恒等射のみを持つモノイダル圏としてのモノイド $(\mathbb{N}, +)$ です。
2. 移動によってレイヤーの数が維持されるため、クラスに対して定義され、合成の下で数値が追加されます。 $e \circ d \sim 1_p$ の場合、$d$ と $e$ の数値の合計は 0 になります。したがって、どちらにも層はなく、$d$ は恒等になります。
3. 文字 $a$ と $b$、ボックス $f \colon a \to b$ と $g \colon b \to a$、ルール $g \circ f = 1_a$ と $f \circ g = 1_b$ を考えてみましょう。
:::

::: solution exr:strd-mirror
1. 結合法則の鏡像は、同じ法則の表と裏を入れ替えたものです。 2 つのユニットのルールが入れ替わります。
2. 単位ルールと $z$ のルールにより、$z = z \circ m \circ (i \otimes 1) = m \circ (z \otimes 1) \circ (i \otimes 1) = m \circ (z i \otimes 1)$ が得られます。鏡像には、$m \circ (1 \otimes z) = z \circ m$ の場合は $z = m \circ (1 \otimes z i)$ と表示されます。
3. $\delta \colon a \to a \, a$ および $e \colon a \to ()$ のコモノイドの場合: $(z \otimes 1) \circ \delta = \delta \circ z$ の場合は、$z = (e z \otimes 1) \circ \delta$。
:::

::: solution exr:strd-functor-image
1. $v = r(s(f))$ と $w = r(t(f))$ を使用すると、$(FX)_f = \varphi_w^{-1} \circ F(X_f) \circ \varphi_v$ を設定します。
2. ブラケットで囲まれた合成を段階的にチェックするだけで十分です。形式的同型写像 $c$ の場合、方程式 $\varphi_w \circ c(FX) = F(c(X)) \circ \varphi_v$ は @thm:mlch-iterated の一部です。ステップ $z[X_f]$ では、括弧で囲まれた単語 $z$ に対して帰納法を使用します。 $z = \bullet$ の場合はパート 1 の定義です。$z = z' \otimes y$ の場合は $\varphi_z = \varphi \circ (\varphi_{z'} \otimes \varphi_y)$ があり、このクレームは $z'$ のクレームと $\varphi$ の自然性から派生します。 $z = y \otimes z'$のケースも同様です。
3. $d_{v, w}(X) = e_{v, w}(X)$ の場合、パート 2 により $\varphi_w \circ d_{v, w}(FX) = \varphi_w \circ e_{v, w}(FX)$ となり、$\varphi_w$ は同型です。
:::

::: solution exr:strd-composite
画像は $L' \, L$ のストランドから始まります。その右側では $\eta$ の弧が開き、その下に $R \, L$ があり、その内側で $\eta'$ の弧が開きます。次に、$\varepsilon$ は最初の $L$ と $R$ を結合し、$\varepsilon'$ は最初の $L'$ と $R'$ を結合します。数式では、レイヤーは次のようになります。
$$ L' L \eta , \quad L' L R \eta' L , \quad L' \varepsilon R' L' L , \quad \varepsilon' L' L . $$
ボックス $\eta'$ と $\varepsilon$ が並んでおり、左側に $\varepsilon$ があります。それらを交換します。
$$ L' L \eta , \quad L' \varepsilon L , \quad L' \eta' L , \quad \varepsilon' L' L . $$
最初の 2 つのレイヤーは $L' \bigl( (\varepsilon L) \circ (L \eta) \bigr) = 1$ です。最後の 2 つは $\bigl( (\varepsilon' L') \circ (L' \eta') \bigr) L = 1$ です。他のジグザグ方程式も同様に続きます。
:::

::: solution exr:strd-random
`examples/F14/strings` フォルダー内の Go パッケージ `strings` にはこのプログラムが含まれており、そのテストでは乱数の開始を固定してこれら 2 つの実行が行われます。上下にストランドがある 8 つのボックスの場合、最小クラスには 1 つの図があり、中央値は 77、最大クラスは 888 でした。これは、$8! = 40320$ をはるかに下回っています。 $() \to a$ と $a \to ()$ を含む 6 つのボックスの数は、6、211、5670 でした。最後の 1 つは $6! = 720$ よりも大きくなっています。したがって、空のワードを使用すると、@ex:strd-cup のように、ボックスの 1 つのオーダーが複数の図に属することができます。数値は異なりますが、2 回目の実行では大きなクラスが表示されるはずです。
:::

::: solution exr:strd-lean
補題 `whisker_exchange` は交換の動きです。残りは、ウィスカリングが複合材料を尊重するというルールです。

```lean
example {C : Type*} [Category C] [MonoidalCategory C] {A B D A' B' D' : C}
    (f : A ⟶ B) (g : B ⟶ D) (h : A' ⟶ B') (k : B' ⟶ D') :
    (f ▷ A' ≫ B ◁ h) ≫ (g ▷ B' ≫ D ◁ k) = (f ≫ g) ▷ A' ≫ D ◁ (h ≫ k) := by
  with_panel_widgets [Mathlib.Tactic.Widget.StringDiagram]
    simp only [comp_whiskerRight, MonoidalCategory.whiskerLeft_comp, Category.assoc]
    rw [← Category.assoc (B ◁ h), whisker_exchange, Category.assoc]
```
:::

::: solution exr:strd-mates
1. 画像には上のストランド $R'$ があります。その左側では、$\eta$ のアークが開き、その下にストランド $R$ および $L$ が表示されます。ボックス $\theta$ は $L$ を $L'$ に変更し、$\varepsilon'$ は $L'$ と $R'$ に結合します。 $\theta = 1_L$ の場合、これは 2 番目のジグザグです。
2. $\hat\theta \circ \hat\theta'$ の画像には、$\eta'$、$\theta'$、$\varepsilon''$、$\eta$、$\theta$、$\varepsilon'$ というレイヤーがあります。ボックス $\eta$ と $\theta$ は最初の 3 つのボックスの左側にあるため、移動するとそれらが上部に表示されます。次に、$\varepsilon'$ は $\theta'$ と $\varepsilon''$ の左側にあるため、両方の上に移動します。新しい注文は、
$$ \eta R'' , \quad R \theta R'' , \quad R L' \eta' R'' , \quad R \varepsilon' L' R'' , \quad R \theta' R'' , \quad R \varepsilon'' . $$
3 番目と 4 番目のレイヤーは $R \bigl( (\varepsilon' L') \circ (L' \eta') \bigr) R'' = 1$ です。残るのは $\theta' \circ \theta$ の仲間です。
3. $\sigma \colon R' \Rightarrow R$ の場合は $\check\sigma = (\varepsilon L') \circ (L \sigma L') \circ (L \eta') \colon L \Rightarrow L'$ とします。 $\sigma = \hat\theta$ を挿入すると、$\varepsilon$ が $\eta$ のターンに移り、$L$ の 1 つのジグザグと $L'$ の 1 つのジグザグが残ります。したがって、$\check\sigma = \theta$、同様に $\theta = \check\sigma$ の場合は $\hat\theta = \sigma$ となります。 $R = R'$ に 2 つの左随伴物 $L$ および $L'$ がある場合、$1_R$ に属する変換は、パート 1 と 2 によって互いに逆になります。
:::

::: solution exr:strd-trees
$r_1 = 1_a$ と $r_{j + 1} = m \circ (r_j \otimes 1) \colon a^{j + 1} \to a$ とします。

*ステップ 1: $m \circ (r_i \otimes r_j) = r_{i + j}$.* $j = 1$ の場合、これが定義です。 $j$ から $j + 1$ へのステップの場合、
$$ m \circ (r_i \otimes r_{j + 1}) = m \circ (1 \otimes m) \circ (r_i \otimes r_j \otimes 1) = m \circ (m \otimes 1) \circ (r_i \otimes r_j \otimes 1) = m \circ (r_{i + j} \otimes 1) = r_{i + j + 1} . $$

*ステップ 2: 各射 $a^k \to a^n$ は、$k_1 + \dots + k_n = k$ とすべての $k_i \ge 1$ を含む $r_{k_1} \otimes \dots \otimes r_{k_n}$ です。* 層の数については帰納法を使用します。層がなければ、すべての $k_i$ は 1 です。最後の層が $(a^j, m, a^l)$ の場合、その上の図は、この形式と $n + 1$ 係数の積です。ボックス $m$ は 2 つの隣接する因子を結合し、ステップ 1 によってそれらは 1 つの因子になります。

*ステップ 3: これらの射は異なります。* オブジェクト $0, 1, 2, \dots$ と減少しない全射写像 $\{1, \dots, k\} \to \{1, \dots, n\}$ を含む圏を、積として隣り合った写像を使用して取得します。厳密なモノイドです。割り当て $X_a = 1$ と $X_m$ マップ $\{1, 2\} \to \{1\}$ は結合法則を満たします。 @prop:strd-presentation により関手が得られます。各値 $i$ を正確に $k_i$ 回受け取るマップに $r_{k_1} \otimes \dots \otimes r_{k_n}$ を送信します。したがって、$k_i$という数字が決まります。

$k_i \ge 1$ で $k = k_1 + \dots + k_n$ を記述する方法は $\binom{k - 1}{n - 1}$ 通りあります。$k$ 点間の $k - 1$ ギャップのうち $n - 1$ を選択します。
:::

::: solution exr:strd-cancel
1. $d \cdot a$ の各レイヤーは $(u, f, v \, a)$ という形式を持ち、最後の文字は追加したストランドに属します。移動がこの形を維持することを示します。 @eq:strd-move の最初のペアでは、2 番目の層は $(u \, t(f) \, v, g, w)$ なので、$w = w' a$ になります。次に、2 番目のペアのレイヤーには、右側に $w' a$ と $v \, t(g) \, w' a$ という単語があり、フォームもあります。他の方向も同様です。すべてのレイヤーから最後の $a$ を削除すると、その移動は $u, v, w'$ という単語を含む移動になります。したがって、$d \cdot a$ から $e \cdot a$ への一連の動きは、$d$ から $e$ への動きを与えます。
2. $\mathsf{Set}$ を $\times$ および $A = \emptyset$ と組み合わせます。 2 つの異なるマップ $h, k \colon Y \to Z$ の場合、$h \times 1_\emptyset$ と $k \times 1_\emptyset$ は両方とも空のマップです。
:::

::: hint exr:strd-normal-form
パート 1 では、ソースもターゲットも空ではないため、ストランドのパスは上の線から各ボックスを通って下の線まで伸びています。他の各ボックスはこのパス上の左側または右側にあり、移動してもこれは変わりません。したがって、最大 2 つのボックスが一度に交換されます。次に、1 つの図上の 2 つの異なる手を共通の図に継続できることを示します。 2 つのレイヤーのペアは互いに素であるか、1 つのレイヤーを共有しています。パート 2 はソースの主定理ですが、そこにはパスがありません。
:::
