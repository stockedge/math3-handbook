---
title: イコライザーとコイコライザー
---

製品はオブジェクトを並べて配置します。次の構築は 2 つの平行射 $f, g \colon X \to Y$ から始まり、それらを最良の方法で等しくします。 $X$ の左側に、$f$ と $g$ が一致するサブオブジェクトが与えられます。 $Y$ の右側には、$f$ と $g$ を強制法的に一致させる商が表示されます。

## イコライザー

::: definition def:lim-equalizer (イコライザーとコイコライザー)
$f, g \colon X \to Y$ を圏 $\mathcal{C}$ の射とする。 $f$ と $g$ の **イコライザー** は、$e \colon E \to X$ と $f \circ e = g \circ e$ の射であり、以下が成り立ちます。 $f \circ h = g \circ h$ を持つ射 $h \colon T \to X$ ごとに、$e \circ u = h$ を持つ $u \colon T \to E$ が 1 つだけ存在します。

$f$ および $g$ の **コイコライザー** は、$q \colon Y \to Q$ と $q \circ f = q \circ g$ の射であり、$k \circ f = k \circ g$ を含む各 $k \colon Y \to Z$ に対して、$v \circ q = k$ を含む $v \colon Q \to Z$ が 1 つだけ存在します。
:::

::: lean def:lim-equalizer
:::

$\mathcal{C}$ のイコライザーは、$\mathcal{C}^{\mathrm{op}}$ のイコライザーです。 @fig:lim-equalizer は、有限集合のマップの 1 つのペアに対して両方のプロパティを描画します。

::: figure fig:lim-equalizer {fig=f6-lim-equalizer width=0.95}
左: $f, g \colon X \to Y$ のイコライザー $e \colon E \to X$、および $f h = g h$ を含むマップ $h \colon T \to X$ (ちょうど 1 つのマップによって $E$ を因数分解する) が破線で示されています。右: 同じペアのコイコライザー $q \colon Y \to Q$、および $Q$ を考慮した $k f = k g$ を含むマップ $k \colon Y \to Z$。プログラムは、$f, g \colon \{0, \dots, 5\} \to \{0, \dots, 3\}$ と $f(x) = x \bmod 4$ および $g(x) = 3x \bmod 4$ を組み合わせます。 $E = \{0, 2, 4\}$ と、$Q$ の 3 つのクラス $\{0\}$、$\{1, 3\}$、$\{2\}$ が見つかります。最大 2 つの要素を含むすべてのセット $T$ と、最大 3 つの要素を含むすべてのセット $Z$ の両方のプロパティをチェックします。
:::

イコライザーは常に単相性 (@def:cat-mono-epi) です。 $u, u' \colon T \to E$ を $e \circ u = e \circ u'$ にします。 $u$ と $u'$ はどちらも射 $h = e \circ u$ から $e$ までの因数分解であり、1 つだけ存在します。つまり$u = u'$。同様に、コイコライザーはエピモーフィズムです。

::: example ex:lim-equalizers (3つのカテゴリーのイコライザー)
1. *セットします* $E = \{x \in X : f(x) = g(x)\}$ と $e$ を含めます。次に$f \circ e = g \circ e$。 $f \circ h = g \circ h$ の場合、各 $h(t)$ は $E$ 内にあります。したがって、$u(t) = h(t)$ は $T \to E$ と $e \circ u = h$ のマップであり、$e$ は単射であるため、これが唯一のものです。
2. *群。* 準同型 $f, g \colon G \to H$ の場合、同じ集合 $E$ はサブグループです: $x, y \in E$ の $f(xy^{-1}) = f(x) f(y)^{-1} = g(x) g(y)^{-1} = g(x y^{-1})$。 $h$ は 1 であるため、集合の写像 $u$ は準同型写像になります。したがって、サブグループ $E$ は $\mathsf{Grp}$ のイコライザーです。 $\mathsf{Ab}$、$\mathsf{Ring}$、$\mathsf{Vect}_K$についても同様です。
3. *スペース。* 連続マップ $f, g \colon X \to Y$ の場合、$E$ に [[部分空間トポロジー|部分空間トポロジー]] を与えます。 $E$ への写像は、包含との複合が (G1, @thm:spq-subspace-universal) である場合に正確に連続します。したがって、$u$ は連続であり、$E$ は $\mathsf{Top}$ のイコライザーです。
:::

@fig:lim-equalizer のマップの場合、$f(x) = g(x)$ は $x \equiv 3x \pmod 4$、つまり $2x \equiv 0 \pmod 4$ を意味します。したがって、$E$ は偶数要素のセット $\{0, 2, 4\}$ です。

準同型のカーネルは特別なイコライザーです。 $\mathsf{Grp}$ には、自明な準同型を表す $1 \colon G \to H$ と書きます。これにより、すべての要素が $1$ に送信されます。

::: proposition prop:lim-kernel-equalizer (カーネルはイコライザーです)
$f \colon G \to H$ を群の準同型とする。インクルージョン $\ker f \to G$ は、$f$ と自明な準同型 $1 \colon G \to H$ のイコライザーです。アーベル群の準同型 $f, g \colon A \to B$ の場合、$\ker(f - g)$ を含めることで、$f$ と $g$ のイコライザーになります。
:::

::: proof
@ex:lim-equalizers により、$f$ と $1$ のイコライザーは、$f$ の [[group-kernel|kernel]] であるサブグループ $\{x \in G : f(x) = 1\}$ になります。アーベル群の場合、$(f - g)(x) = 0$ のときはちょうど $f(x) = g(x)$ となるため、$f$ と $g$ のイコライザーは $\ker(f - g)$ となり、これは $f - g$ と $0$ のイコライザーになります。
:::

::: lean prop:lim-kernel-equalizer
:::

したがって、$\mathsf{Ab}$ では、すべてのイコライザーがカーネルになります。第 9 章では、カーネルとコーカーネルをアーベル圏の基礎とします。

## コイコライザー

コイコライザーとは商のことです。各カテゴリでは、すべての $x$ について $f(x)$ と $g(x)$ を識別する正しい種類の最小関係による商です。

::: example ex:lim-coequalizers (3つのカテゴリーのコイコライザー)
1. *集合* $f(x) \sim g(x)$が$x \in X$に対して生成した$Y$上の同値関係を$\sim$とする。つまり、$\sim$ は、これらのペアを含むすべての等価関係の共通部分です。 [[商セット|商セット]] と同様に、$q \colon Y \to Y/{\sim}$ が $y$ をそのクラスに送信します。続いて$q \circ f = q \circ g$。 $k \colon Y \to Z$ が $k \circ f = k \circ g$ を満たすようにします。関係 $k(y) = k(y')$ は、ペア $(f(x), g(x))$ を含む同値関係であるため、$\sim$ を含みます。したがって、$v([y]) = k(y)$ は明確に定義されており、$q$ がオンになっているため、$v \circ q = k$ を含む唯一のマップになります。
2. *グループ。* 準同型 $f, g \colon G \to H$ の場合、$N$ を要素 $f(x) g(x)^{-1}$ (A3、@def:pres-normal-closure) の $H$ の正規閉包とし、$q \colon H \to H/N$ を商マップとします。 $k \circ f = k \circ g$ の場合、$k$ のカーネルは各 $f(x) g(x)^{-1}$ を含む通常のサブグループであるため、$N$ が含まれます。 A3 では、@prop:hom-universal、$k$ は $H/N$ をまったく 1 つの方法で因数分解します。
3. *スペース。* 連続マップ $f, g \colon X \to Y$ の場合、$Y/{\sim}$ に [[quotient-topology|quotient topology]] を与えます。商から外れたマップは、$q$ との合成が (G1, @thm:spq-quotient-universal) である場合に正確に連続します。したがって、このトポロジーのセットのコイコライザーは、$\mathsf{Top}$ のコイコライザーになります。
:::

@fig:lim-equalizer では、生成ペアは $x = 0, \dots, 5$ の $f(x) \sim g(x)$ です。これらは、$0 \sim 0$、$1 \sim 3$、$2 \sim 2$、$3 \sim 1$、$0 \sim 0$、および $1 \sim 3$ です。したがって、クラスは $\{0\}$、$\{1, 3\}$、$\{2\}$ で、$Q$ には 3 つの要素があります。

その他のコイコライザーは次のとおりです。 $\mathsf{Ab}$ では、アーベル群のすべての部分群が正規であるため、$f, g \colon A \to B$ の等化器は商マップ $B \to B / \operatorname{im}(f - g)$ になります。たとえば、マップ $n \mapsto m n$ とゼロ マップ $\mathbb{Z} \to \mathbb{Z}$ の等化器は商マップ $\mathbb{Z} \to \mathbb{Z}/m$ です。 $\mathsf{Top}$ では、$f, g \colon \{\ast\} \to [0, 1]$ が点 $0$ と $1$ を選択します。彼らのコイコライザーは間隔の両端を接着し、円を与えます。ポセットの範疇では、2 つの平行射は常に等しい。したがって、$f = g \colon x \to y$ のペアには、コイコライザー $1_y$ とイコライザー $1_x$ があります。ポーズセットのコイコライザーは何も新しいことを教えてくれません。

## Union-find によるコイコライザー

有限集合の場合、$(f(x), g(x))$ のペアによって生成される同値関係は計算です。パッケージ `finlim` は、Tarjan の Union-find 構造を使用して、セット $\{0, \dots, m - 1\}$ をパーティションとして保存します。各クラスにはルートがあり、`Find` は要素のクラスのルートを返し、`Union` は 2 つのクラスを結合します。

::: algorithm alg:lim-coeq (有限集合の 2 つのマップのコイコライザー)
1. $\{0, \dots, m - 1\}$ の 1 要素クラスへの分割から開始します
2. ソース内の各 $x$
3. | $f(x)$ および $g(x)$ のクラスに参加します
4. 要素の小さい順にクラスに番号を付け、各要素のクラスを返します。
:::

::: lean alg:lim-coeq
:::

```go file=examples/F6/finlim/finlim.go region=coequalizer
u := NewUnionFind(m)
for a := range f {
    u.Union(f[a], g[a]) // f(a) and g(a) must have the same image
}
return u.Classes()
```

最後の分割は、ペアによって生成される同値関係です。各結合は生成ペアを 1 つのクラスに配置するため、最終的なリレーションにはペアが含まれます。各結合は、生成されたリレーションでもマージする必要がある 2 つのクラスをマージするため、最終的なリレーションは最小のリレーションになります。テスト `TestCoequalizer` は、$0 \mapsto 0$、$1 \mapsto 1$ と $0 \mapsto 1$、$1 \mapsto 2$ によって与えられる 2 つのマップ $\{0, 1\} \to \{0, 1, 2\}$ を受け取ります。 1 つのクラスが見つかります。生成ペア $0 \sim 1$ と $1 \sim 2$ は、3 つの要素すべてを連鎖させます。同じテストで、$x \ne x + 1$ 以降、これらのマップのイコライザーが空であることを確認します。

@sec:lim-pullbacks の関数 `Pushout` は、素の結合で同じループを実行し、@sec:lim-general の関数 `Colimit` は、ダイアグラムのすべてのセットの素の結合で同じループを実行します。

::: check chk:lim-equalizers
1. $f(x) = x^2$ および $g(x) = x$ の $\mathsf{Set}$ でイコライザーをマップ $\mathbb{R} \to \mathbb{R}$ として見つけます。
2. $\mathbb{Z}$ から $\mathbb{Z}$ までのマップ $n \mapsto 2n$ および $n \mapsto 5n$ の $\mathsf{Ab}$ でコイコライザーを見つけます。
3. $f, g \colon \{0, 1, 2\} \to \{0, \dots, 5\}$ を $f(x) = x$ および $g(x) = x + 3$ とします。コイコライザーにはいくつのクラスがありますか?
:::
