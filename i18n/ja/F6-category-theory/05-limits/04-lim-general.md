---
title: 図の限界
---

プロダクト、イコライザー、プルバック、ターミナル オブジェクトには共通の形状が 1 つあります。それぞれはいくつかのオブジェクトと射から始まり、与えられた射と一致するすべてのオブジェクトに対して射をもつ最良のオブジェクトを求めます。このセクションでは、インデックスの小さなカテゴリに対してその形状を 1 回説明します。

## ダイアグラムとコーン

::: definition def:lim-diagram (ダイアグラム)
$\mathcal{C}$ をカテゴリ、$J$ を小さなカテゴリとします。 **カテゴリ内の図** 形状 $J$ の $\mathcal{C}$ は関手 $D \colon J \to \mathcal{C}$ です。 $J$ が有限個の射をもつとき、それは有限です。
:::

::: lean def:lim-diagram
:::

形状は、ダイアグラムにどのオブジェクトと射があるかを示しており、関手 $D$ はそれらを $\mathcal{C}$ に描画します。前のセクションの形状は次のとおりです。

1. 空のカテゴリ: 空の図。
2. 集合 $I$ 上の [[離散カテゴリ|離散カテゴリ]]: 射を持たず恒等式を持つオブジェクトのファミリー $(X_i)_{i \in I}$。
3. 並列ペア $0 \rightrightarrows 1$ (@ex:cat-finite): 2 つの射 $f, g \colon X \to Y$。
4. cospan $0 \to 2 \leftarrow 1$: 2 つの射 $f \colon X \to Z$ および $g \colon Y \to Z$。
5. スパン $1 \leftarrow 0 \to 2$: 2 つの射 $f \colon A \to B$ および $g \colon A \to C$。
6. ポセット $\mathbb{N}$、またはその逆: チェーン $X_0 \to X_1 \to X_2 \to \cdots$、またはタワー $\cdots \to X_2 \to X_1 \to X_0$。

::: definition def:lim-cone (コーンとココネ)
$D \colon J \to \mathcal{C}$を図にします。 **ダイアグラム上の円錐** $D$ は、オブジェクト $T$、頂点であり、$J$ の各オブジェクト $i$ の射 $t_i \colon T \to D(i)$ を持ち、$J$ の各射 $u \colon i \to j$ の $D(u) \circ t_i = t_j$ になります。 $(T, t)$ から $(T', t')$ までの円錐の射は、$i$ ごとに $t'_i \circ m = t_i$ を持つ射 $m \colon T \to T'$ になります。

**ダイアグラム上のココネ** $D$ は、各 $u \colon i \to j$ の $s_j \circ D(u) = s_i$ などの射 $s_i \colon D(i) \to S$ を持つオブジェクト $S$ です。
:::

::: lean def:lim-cone
:::

$D$ 上の円錐とその射は、$\mathcal{C}$ の構成を持つカテゴリを形成します。ダイアグラム $D \colon J \to \mathcal{C}$ 上の円錐は、ダイアグラム $D^{\mathrm{op}} \colon J^{\mathrm{op}} \to \mathcal{C}^{\mathrm{op}}$ 上の円錐です。

頂点が $T$ の円錐は自然な変換です。 $\Delta T \colon J \to \mathcal{C}$ を定関数子とし、$\Delta T(i) = T$ と $\Delta T(u) = 1_T$ とします。自然変換 $t \colon \Delta T \Rightarrow D$ にはコンポーネント $t_i \colon T \to D(i)$ があり、$u \colon i \to j$ の二乗は $D(u) \circ t_i = t_j \circ 1_T$ となります。これがコーンの状態です。

## 限界

::: definition def:lim-limit (制限と限界)
**ダイアグラムの制限** $D \colon J \to \mathcal{C}$ は、$D$ 上の円錐 $(L, p)$ であり、$D$ 上の各円錐 $(T, t)$ に対して、$J$ のすべてのオブジェクト $i$ に対して $p_i \circ u = t_i$ を持つ射 $u \colon T \to L$ が 1 つだけ存在します。 **ダイアグラムの極限** $D$ は、ココネ $(S, s)$ であり、ココネ $(T, t)$ ごとに、$i$ ごとに $v \circ s_i = t_i$ を持つ $v \colon S \to T$ が 1 つだけ存在します。
:::

::: lean def:lim-limit
:::

したがって、リミットは $D$ 上の円錐のカテゴリの終端オブジェクトであり、コリミットは円錐のカテゴリの最初のオブジェクトです。極限の頂点については $\lim D$ と書き、コリミットの頂点については $\operatorname{colim} D$ と書きます。射影 $p_i$ は極限の射影であり、$s_i$ は射影や集合の包含ではない場合でも、コリミットの包含です。 @fig:lim-cone は、cospan 形状の円錐、限界、因数分解を描画します。

::: figure fig:lim-cone {fig=f6-lim-cone width=0.7}
形状 $\bullet \to \bullet \leftarrow \bullet$ の図上の円錐とその因数分解。図は$f \colon X \to Z \leftarrow Y \colon g$です。頂点 $T$ を持つ円錐には、$X$、$Y$、$Z$ への脚があり、三角形は交換されます。 $Z$ への脚は $f \circ t_X = g \circ t_Y$ であるため、図面では $T$ については省略し、$L$ についてはミュートされた $p_Z$ を描画します。すべてのコーンは、破線の 1 つのマップによって制限 $L$ を考慮します。このプログラムは、$X = \{0, 1, 2, 3\}$、$Y = \{0, 1, 2\}$、$Z = \{0, 1\}$、および $f$ と $g$ の剰余を $2$ で割ったものを受け取ります。互換性のあるファミリ $(x, y, z)$ として $L$ を計算し、それらの $6$ を見つけて、$43$ のそれぞれが、正確に 1 つのマップによって $L$ を介して最大 2 つの要素の頂点を持つ円錐形であることを確認します。
:::

前のセクションは @def:lim-limit のケースです。離散図 $(X_i)$ 上の円錐は、条件のない射影 $T \to X_i$ の族であるため、極限は積 (@def:lim-product) です。並列ペア上のコーンは、$t_0 \colon T \to X$、$t_1 \colon T \to Y$ と $f \circ t_0 = t_1$、$g \circ t_0 = t_1$ のペアです。これは $t_0$ によって修正され、$f \circ t_0 = g \circ t_0$ を満たす必要があるため、制限はイコライザー (@def:lim-equalizer) になります。同様に、cospan の制限はプルバックであり、空のダイアグラムの制限は終端オブジェクトです。これらの形状の限界は、余積、等化器、プッシュアウト、および初期オブジェクトです。

::: theorem thm:lim-unique (制限は独特です)
$(L, p)$ と $(L', p')$ を 1 つの図 $D$ の極限とする。すべての $i$ に対して、$p_i \circ m = p'_i$ を伴う射 $m \colon L' \to L$ が 1 つだけあり、$m$ は同型射です。 2 つのコリミットについても同じことが当てはまります。
:::

::: proof
2 つの制限は、$D$ を超える円錐のカテゴリの終端オブジェクトです。 @prop:lim-terminal-unique により、錐体 $m \colon (L', p') \to (L, p)$ の射は 1 つだけ存在し、これは錐体の同型です。その逆は円錐の射なので、$\mathcal{C}$ の同型です。コリミットの場合は双対ステートメントです。
:::

::: lean thm:lim-unique
:::

この定理は、2 つの極限が等しいとは言っておらず、$L$ と $L'$ がそれらの間に同型を 1 つだけ持つとも言っていません。それは、1 つの同型写像が射影を尊重し、1 つのみであると述べています。 2 つ以上の要素を持つ集合 $X$ の積 $X \times X$ の場合、2 つの座標の交換は射影を考慮しない $X \times X$ の同型写像となります。

## 表現としての限界

第 4 章では、表現によるすべての普遍的性質の一意性の 2 番目の証明を示しました。制限は一例です。オブジェクト $T$ の場合、$\operatorname{Cone}(T, D)$ を $D$ 上の頂点 $T$ の円錐のセットとします。射 $h \colon T' \to T$ は、脚 $t_i \circ h$ を持つ円錐 $(T, t)$ を円錐 $(T', t \circ h)$ に送ります。これにより、$\mathcal{C}$ が局所的に小さい場合、$\operatorname{Cone}(-, D)$ が $\mathcal{C}$ のプリシーフになります。

::: proposition prop:lim-representation (限界は円錐を表します)
$\mathcal{C}$ を局所的な小さなカテゴリとし、$D \colon J \to \mathcal{C}$ を図とします。コーン $(L, p)$ は、プレシーフ $\operatorname{Cone}(-, D)$ のユニバーサル要素である場合、まさに $D$ の制限です。次に、マップ $u \mapsto p \circ u$ は自然同型写像 $\operatorname{Hom}(-, L) \cong \operatorname{Cone}(-, D)$ を形成します。
:::

::: proof
$\operatorname{Cone}(-, D)$ のユニバーサル要素は、オブジェクト $L$ と要素 $p \in \operatorname{Cone}(L, D)$ であり、各要素 $t \in \operatorname{Cone}(T, D)$ は、正確に 1 つの $u \colon T \to L$ (@def:yon-universal-element) に対して $\operatorname{Cone}(u, D)(p) = p \circ u$ になります。 @def:lim-limitの状態です。 @prop:yon-universal により、普遍要素は自然同型 $u \mapsto p \circ u$ を与えます。
:::

::: lean prop:lim-representation
:::

この命題では、@thm:lim-unique は @thm:yon-unique のケースになります。この命題は、$\operatorname{Hom}(T, \lim D)$ が $T$ を頂点とする円錐の集合であるとも述べています。この意味で、限界はすべての円錐の対象となります。

## セットの制限

$\mathsf{Set}$ では、頂点 $\{\ast\}$ を持つ円錐は要素 $x_i = t_i(\ast) \in D(i)$ のファミリーであり、オブジェクトごとに 1 つずつ、$u \colon i \to j$ ごとに $D(u)(x_i) = x_j$ があります。そのような家族を互換性と呼びます。 @prop:lim-representation までに、これらのファミリは制限の要素でなければなりません。

::: proposition prop:lim-set (集合の極限と極限)
$D \colon J \to \mathsf{Set}$ を図にして、$J$ を小さくします。

1. 互換性のあるファミリ $(x_i) \in \prod_i D(i)$ のセット $L$ は、投影 $p_i(x) = x_i$ を使用すると、$D$ の制限になります。
2. $\sim$ を、$u \colon i \to j$ および $x \in D(i)$ ごとに $(i, x) \sim (j, D(u)(x))$ によって生成された素結合 $\coprod_i D(i)$ 上の同値関係とします。 $\coprod_i D(i) / {\sim}$ と $s_i(x) = [(i, x)]$ の商は、$D$ の限界です。
:::

::: proof
1. それぞれの $p_i$ がマップ、$D(u) \circ p_i = p_j$ が互換性の条件であるため、$(L, p)$ がコーンになります。 $(T, t)$ を円錐とします。 $\tau \in T$ の場合、$D(u)(t_i(\tau)) = t_j(\tau)$ 以降、ファミリー $(t_i(\tau))_i$ と互換性があります。したがって、$m(\tau) = (t_i(\tau))_i$ は、$p_i \circ m = t_i$ を含むマップ $T \to L$ です。これらの方程式は $m(\tau)$ の各座標を固定するため、これが唯一のものです。
2. $(i, x) \sim (j, D(u)(x))$ 以降、マップ $s_i$ はココネを形成します。 $(T, t)$ をココネとします。ペア $(i, x)$ および $(j, y)$ の関係 $t_i(x) = t_j(y)$ は同値関係であり、$t_j(D(u)(x)) = t_i(x)$ 以降の生成ペアが含まれています。したがって、$v([(i, x)]) = t_i(x)$ は $v \circ s_i = t_i$ と明確に定義されています。すべてのクラスが何らかの $s_i(x)$ であるため、これが唯一のそのようなマップです。
:::

::: lean prop:lim-set
:::

コスパパンの場合、これは @ex:lim-pullbacks のファイバー積を与え、並列ペアの場合、イコライザーと、@ex:lim-equalizers および @ex:lim-coequalizers のコイコライザーを与えます。

## 有限集合の計算限界

パッケージ `finlim` は、第 1 章のパッケージ `fincat` の有限カテゴリからの有限集合の図を関手として格納します。オブジェクト $i$ の集合は $\{0, \dots, n_i - 1\}$ であり、各射にはその写像のテーブルがあります。関数 `Limit` は、検索によって互換性のあるファミリをリストします。これは、$0, 1, 2, \dots$ の順序で一度に 1 オブジェクトずつエントリを修正し、修正されたオブジェクト間の 1 つの射が失敗するとすぐに部分ファミリを削除します。

::: algorithm alg:lim-finset (有限集合の有限図の極限)
1. オブジェクト $k$ のエントリを埋めます。$x_0, \dots, x_{k-1}$ は固定され互換性があります。
2. |すべてのエントリが修正された場合は、ファミリーを保持して戻ります
3. | $D(k)$ の各 $v$
4. | | $x_k = v$を設定
5. | | $i, j \le k$ および $k \in \{i, j\}$ を持つ各射 $u \colon i \to j$ が $D(u)(x_i) = x_j$ を持つ場合
6. | | | $k + 1$ にエントリを入力してください
:::

::: lean alg:lim-finset
:::

```go file=examples/F6/finlim/finlim.go region=limit
var fill func(k int)
fill = func(k int) { // the entries x_0, ..., x_{k-1} are fixed and compatible
    if k == C.Objects {
        out = append(out, append([]int{}, x...))
        return
    }
    for v := 0; v < d.Size[k]; v++ {
        x[k] = v
        ok := true
        for f := range C.Src { // test each morphism between fixed objects
            i, j := C.Src[f], C.Tgt[f]
            if i <= k && j <= k && (i == k || j == k) && d.Map[f][x[i]] != x[j] {
                ok = false
                break
            }
        }
        if ok {
            fill(k + 1)
        }
    }
}
fill(0)
```

各射は、その 2 つの端のうちの後の方がエントリを取得したときに 1 回テストされます。したがって、検索では、互換性のある @prop:lim-set ファミリが正確に保持されます。関数 `Colimit` は、@sec:lim-equalizers の `Coequalizer` と同様に、union-find によって @prop:lim-set のコリミットを計算します。

検索では @prop:lim-set が使用されるため、その答えは依然として @def:lim-limit に対するチェックが必要です。関数 `IsLimitCone` は、円錐 $(L, p)$ とサイズ $t$ を受け取ります。これは、頂点 $\{0, \dots, t - 1\}$ を持つすべての円錐と、この頂点から $L$ までのすべてのマップをリストし、各円錐の因数分解をカウントします。

::: algorithm alg:lim-check (リミットコーンのプロパティを確認する)
1. 頂点 $\{0, \dots, t - 1\}$ をもつ $D$ 上の各錐体 $q$
2. |オブジェクト $i$ ごとに、頂点から $p_i \circ u = q_i$ を含む $L$ までのマップ $u$ をカウントします。
3. |カウントが $1$ でない場合は、$(L, p)$ が制限ではないことを報告します
:::

::: lean alg:lim-check
:::

```go file=examples/F6/finlim/finlim.go region=check
for _, q := range d.Cones(t) {
    found := 0
    for _, u := range us { // count the maps u with p_i ∘ u = q_i for each i
        ok := true
        for i := range q {
            for a := range u {
                if p[i][u[a]] != q[i][a] {
                    ok = false
                }
            }
        }
        if ok {
            found++
        }
    }
    if found != 1 {
        return false, fmt.Sprintf("a cone factors in %d ways", found)
    }
}
```

チェックは徹底的で時間がかかります。サイズ制限 $n$ に対して、$n^t$ マップ $u$ があります。これは公式のテストではなく、定義のテストです。テスト `TestProductOfTwoAndThree` は、サイズ $2$ と $3$ のセットの積を計算し、`IsLimitCone` は、$3$ までの頂点サイズごとにそれを受け入れます。ペアが欠落している $5$ 要素を含むコーンと、ペア $(1, 1)$ を繰り返す $6$ 要素を含むコーンは拒否されます。テスト `TestPullback` は、点上の積である cospan $\{0, 1\} \to \{\ast\} \leftarrow \{0, 1, 2\}$ の $6$ ファミリを見つけ、$2$ までの頂点サイズに対する @fig:lim-pullback のパリティ ファイバー積をチェックします。

## 塔と鎖

タワーの制限により、古いオブジェクトから新しいオブジェクトが構築されます。素数 $p$ を修正し、$n \ge 1$ を $D(n) = \mathbb{Z}/p^n$ とし、リダクション マップ $\mathbb{Z}/p^{n+1} \to \mathbb{Z}/p^n$ を使用します。 @prop:lim-set により、$\mathsf{Set}$ の制限は、$(x_n)$ と $x_n \in \mathbb{Z}/p^n$ および $x_{n+1} \equiv x_n \pmod{p^n}$ のシーケンスのセットになります。 @fig:lim-padic は、$p = 2$ のタワーの最初の 3 セットを描画します。

::: figure fig:lim-padic {fig=f6-lim-padic width=0.7}
タワー $\mathbb{Z}/8 \to \mathbb{Z}/4 \to \mathbb{Z}/2$ と互換性のあるファミリー。各残基には、次の列の残りの部分までの線があります。互換性のあるファミリーは、線で結ばれた各列の 1 つの残基を選択します。アクセント ファミリは $(7, 3, 1)$ で、2 進数がすべて $1$ である $-1$ のイメージです。プログラムは、タワーに正確に $8$ 互換性のあるファミリー (各残基 mod $8$ に 1 つずつ) があることを確認します。 $\mathbb{Z}/2^{10}$ までのタワーについては、$-1$ のファミリーが $(2^n - 1)_n$ であることを確認します。
:::

縮約は環準同型であるため、シーケンスは項ごとに追加および乗算できます。これらの操作により、制限はリングになり、@sec:lim-preservation は、それが $\mathsf{Ring}$ の制限であることを示します。互換性のあるシーケンスには、基本 $p$ 桁 $c_0, c_1, \dots$ と $x_n = c_0 + c_1 p + \dots + c_{n-1} p^{n-1}$ mod $p^n$ があります。これらは、N3 (@def:cmpl-p-adic-numbers) の [[p-adic-number|p-adic integers]] $\mathbb{Z}_p$ の桁であり、その部分和は $x_n$ です。したがって、制限は距離なしで構築された $\mathbb{Z}_p$ のコピーです。整数 $-1$ は、@fig:lim-padic のように、すべての桁が $p - 1$ であるファミリー $x_n = p^n - 1$ を与えます。テスト `TestTwoAdic` は、$\mathbb{Z}/64$ までのタワーの制限を計算します。これには、$\mathbb{Z}/64$ の要素ごとに 1 つずつ、$64$ ファミリがあり、$-1$ のファミリは $(2^n - 1)_n$ です。

有限タワー $D(N) \to \dots \to D(1)$ には、その最初の項である極限 $D(N)$ があります。すべての $n$ のタワーには、各 $D(n)$ よりも大きな制限があり、各数字のシーケンスがファミリーを表すため、実際には数えられません。

チェーンの限界は結合です。 $X_0 \subseteq X_1 \subseteq X_2 \subseteq \cdots$ をセットとし、包含をマップとして使用します。 @prop:lim-set により、コリミットは $X_n$ の素結合であり、各 $x \in X_n$ は $X_{n+1}$ 内のそのコピーで識別されます。したがって、これは結合 $\bigcup_n X_n$ であり、マップ $s_n$ としての包含が含まれます。テスト `TestChainColimit` は、$\{0\} \subseteq \{0, 1\} \subseteq \{0, 1, 2\}$ のコリミットを計算し、$3$ クラスを見つけます。 @sec:lim-filtered は、これらのコリミットをグループで研究します。

::: check chk:lim-general
1. 1 つの射 $f \colon X \to Y$ を持つ、形状 $\mathsf{2}$ の図上の円錐は何ですか? $(X, 1_X, f)$ が限界であることを示します。
2. タワー $\mathbb{Z}/9 \to \mathbb{Z}/3$ の $\mathsf{Set}$ での制限と、すべての $\mathbb{Z}/3^n$ のタワーでの整数 $5$ の互換性のあるファミリを見つけます。
3. $J$ が 1 つのオブジェクトとグループ $G$ の射を持つとすると、ダイアグラム $D \colon J \to \mathsf{Set}$ は集合 $X$ に対する $G$ のアクションになります。 $\lim D$ が固定点の集合であり、$\operatorname{colim} D$ が軌道の集合であることを示します。
:::
