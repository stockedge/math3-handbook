---
title: 一般的な随伴関数定理
---

このセクションでは、前の 2 つのセクションをまとめます。 $X$ の左随伴は、$X$ と $G$ から構築されたカテゴリの初期オブジェクトです。 $G$ が制限を保持すると、このカテゴリは完全になり、解セット条件により弱い初期セットが与えられます。

## カンマカテゴリ

::: definition def:aft-comma (カンマカテゴリ)
$G \colon \mathcal{D} \to \mathcal{C}$ を関手とし、$X$ を $\mathcal{C}$ のオブジェクトとします。 **カンマ カテゴリ** $(X \downarrow G)$ は、オブジェクトとして、$\mathcal{D}$ のオブジェクト $A$ と射 $a \colon X \to G(A)$ のペア $(A, a)$ を持ちます。射ＺＸＱ８ＱＸＺは、ＺＸＱ１１ＱＸＺとのＺＸＱ１０ＱＸＺの射ＺＸＱ９ＱＸＺである。コンポジットとアイデンティティは $\mathcal{D}$ のものです。
:::

::: lean def:aft-comma
:::

関手 $(A, a) \mapsto A$ は、$(X \downarrow G)$ から $\mathcal{D}$ への忘却関手です。 $(A, a)$ から $(B, b)$ へのホムセットは $\mathcal{D}(A, B)$ のサブセットであるため、$(X \downarrow G)$ は局所的に小さくなります。 $\mathcal{C} = \mathsf{Set}$ と $X = \{\ast\}$ の場合、射 $\{\ast\} \to G(A)$ は $G(A)$ の要素になります。すると、$(\{\ast\} \downarrow G)$ は @def:yon-elements の要素 $\operatorname{el}(G)$ のカテゴリになります。一般的には、$(X \downarrow G) = \operatorname{el}(\mathcal{C}(X, G(-)))$。 3 つの例が続きます。

1. $U \colon \mathsf{Grp} \to \mathsf{Set}$ を忘却関手とし、$S$ を集合とします。 $(S \downarrow U)$ のオブジェクトは写像 $f \colon S \to H$ を持つ群 $H$ であり、射は $S$ からの写像と可換な準同型写像です。
2. $G \colon Q \to P$ を関手として、ポーズセット間の単調マップとする。 $x \in P$ の場合、カンマ カテゴリ $(x \downarrow G)$ は、$Q$ の順序を持​​つセット $\{ y \in Q : x \le G(y) \}$ です。
3. $I \colon \mathsf{CHaus} \to \mathsf{Top}$ をコンパクト ハウスドルフ空間の完全なサブカテゴリの包含とし、$X$ を空間とします。 $(X \downarrow I)$ のオブジェクトは、連続写像 $X \to K$ を持つコンパクトなハウスドルフ空間 $K$ です。

::: lemma lem:aft-comma-initial (ユニバーサルアローは初期オブジェクトです)
$(A, \eta)$ のペアは、まさに $(X \downarrow G)$ の初期オブジェクトである場合、$X$ から $G$ へのユニバーサル矢印です。したがって、$(X \downarrow G)$ が $\mathcal{C}$ の各オブジェクト $X$ の初期オブジェクトを持っているとき、$G$ は左随伴ジョイントを持ちます。
:::

::: proof
@def:adj-universal-arrow により、$(X \downarrow G)$ の各オブジェクト $(Y, f)$ に $G(h) \circ \eta = f$ を持つ $h \colon A \to Y$ が 1 つだけある場合、$(A, \eta)$ はユニバーサルです。これらの $h$ は射 $(A, \eta) \to (Y, f)$ なので、これは $(A, \eta)$ が初期であることを示しています。 2 番目のステートメントの後に @thm:adj-universal-arrows が続きます。
:::

::: lean lem:aft-comma-initial
:::

::: lemma lem:aft-comma-complete (カンマカテゴリが完了しました)
$\mathcal{D}$ を完了させ、$G \colon \mathcal{D} \to \mathcal{C}$ が制限を維持するようにします。次に、$(X \downarrow G)$ は $\mathcal{C}$ の各オブジェクト $X$ に対して完了し、$\mathcal{D}$ へのその忘却関手は制限を保持します。
:::

::: proof
$K \colon J \to (X \downarrow G)$ を $J$ が小さい、$K(j) = (A_j, a_j)$ がある図とする。 $(L, p)$を$\mathcal{D}$におけるダイアグラム$j \mapsto A_j$の極限とする。 $G$ は制限を維持するため、$(G(L), G(p))$ は $j \mapsto G(A_j)$ の制限となります。 $J$ の各 $u \colon j \to j'$ について、$K(u)$ はカンマ圏の射なので、$G(K(u)) \circ a_j = a_{j'}$ になります。したがって、$a_j$ は $X$ から円錐を形成し、すべての $j$ に対して $G(p_j) \circ \ell = a_j$ を持つ $\ell \colon X \to G(L)$ が 1 つだけ存在します。次に、各 $p_j$ は射 $(L, \ell) \to (A_j, a_j)$ であり、これらは $K$ 上で円錐を形成します。

$(B, b)$ を射影 $q_j \colon (B, b) \to (A_j, a_j)$ の円錐を持つオブジェクトとする。 $q_j$ は、$\mathcal{D}$ の $j \mapsto A_j$ の上に円錐を形成するため、すべての $j$ に対して、$p_j \circ m = q_j$ を持つ $m \colon B \to L$ が 1 つだけ存在します。次に、すべての $j$ に対して $G(p_j) \circ G(m) \circ b = G(q_j) \circ b = a_j$、つまり $\ell$ の一意性により $G(m) \circ b = \ell$ になります。したがって、$m$ は射 $(B, b) \to (L, \ell)$ であり、$p_j \circ m = q_j$ を持つ唯一のものです。したがって、$(L, \ell)$ は $K$ の制限であり、脚は $p_j$ です。
:::

::: lean lem:aft-comma-complete
:::

## 解の設定条件

$\mathcal{D}$ が完了し、$G$ が制限を保持する場合、@lem:aft-comma-complete、@thm:aft-initial、および @lem:aft-comma-initial は、各カンマ カテゴリが弱い初期セットを持つとすぐに左随伴を与えます。これがフロイドの状態です。

::: definition def:aft-solution-set (解セット条件)
関手 $G \colon \mathcal{D} \to \mathcal{C}$ は、$\mathcal{C}$ の各オブジェクト $X$ が次のプロパティを持つ射の集合 $f_i \colon X \to G(A_i)$、$i \in I$ を持つ場合、**解集合条件** を満たします。一部の $i \in I$ および一部の $h \colon A_i \to Y$ では、各射 $f \colon X \to G(Y)$ は $f = G(h) \circ f_i$ になります。 $(A_i, f_i)$ のペアのセットは、$X$ で設定されたソリューションです。
:::

::: lean def:aft-solution-set
:::

したがって、$X$ に設定された解は、$(X \downarrow G)$ の弱い初期セットになります。射 $h$ は一意である必要はありません。 @fig:aft-solution-set は、条件とその有限の場合を示します。 4 つの例が続きます。

::: figure fig:aft-solution-set {fig=f6-aft-solution-set width=0.9}
ソリューション セット条件は、オブジェクトのセットによる因数分解として設定されます。左: オブジェクト $X$ における関手 $G$ の条件。各射 $f \colon X \to G(Y)$ は、破線の射 $h \colon A_i \to Y$ によって、解セットの射 $f_i \colon X \to G(A_i)$ の 1 つを介して $f = G(h) \circ f_i$ として因数分解されます。右: 1 つの要素を持つセット $\{x\}$ から対称グループ $S_3$ へのマップ ($S_3$ の各要素に 1 つ)、および各マップのイメージが生成するサブグループ。各マップはそのサブグループの包含を考慮しているため、5 つのサブグループが $\{x\}$ から $S_3$ までのマップのソリューション セットを形成します。プログラムは、各要素が生成するサブグループを計算します。 $1$、$2$、$2$、$2$、$3$ の順序の $5$ が存在すること、およびマップ $x \mapsto \sigma$ が $\sigma$ が生成するサブグループ内の値を取得することをチェックします。
:::

1. $\mathcal{D}$ が小さい場合、$(A, f)$ と $f \colon X \to G(A)$ のすべてのペアが集合を形成し、この集合が $X$ での解集合になります。したがって、小さなカテゴリの各関子は条件を満たします。これは、ポーズセット間のモノトーン マップをカバーします。
2. $G$ に左随伴 $F$ がある場合、単一ユニット $\eta_X \colon X \to G(F(X))$ は、@def:adj-universal-arrow によって $X$ に設定された解になります。
3. 忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ の場合、各マップ $f \colon S \to H$ はサブグループ $\langle f(S) \rangle$ を介して因数分解されます。これらのサブグループのサイズには制限がありますが、適切なクラスを形成します。 @sec:aft-free-groups は、同型までのそれらのセットを選択します。
4. @sec:aft-question の関手 $G \colon \mathsf{Ord}^{\mathrm{op}} \to \mathbf{1}$ は条件に失敗します。 $\ast$ で設定された解は、$\mathsf{Ord}^{\mathrm{op}}$ の弱い初期値である順順序数のセット $W$ になりますが、@sec:aft-initial は、存在しないことを示しました。

## 定理

::: theorem thm:aft-general (一般的な随伴関数定理)
$\mathcal{D}$ を完全なカテゴリとし、$G \colon \mathcal{D} \to \mathcal{C}$ を関子とします。次に、$G$ は、$G$ が制限を保持し、解集合条件を満たしたときに、正確に左随伴を持ちます。
:::

::: proof
$G$ に左随伴がある場合、$G$ は @thm:adj-preserves-limits による制限を保持し、上記の 2 番目のインスタンスによって単位が解セットを形成します。

逆に、$G$ が制限を保持して解セット条件を満たし、$\mathcal{C}$ のオブジェクト $X$ を修正します。 $(X \downarrow G)$ の初期オブジェクトを 4 つのステップで見つけます。

1. カテゴリ $(X \downarrow G)$ は、@lem:aft-comma-complete によって完全で局所的に小さいです。
2. $X$ での解セット $\{(A_i, f_i)\}$ は、$(X \downarrow G)$ の弱い初期セットです。その積は $(P, p)$ で、@lem:aft-comma-complete の証明のように、$P = \prod_i A_i$ と $p \colon X \to G(P)$ は成分 $f_i$ との射です。
3. $(E, x)$ を、$(X \downarrow G)$ 内の $(P, p)$ のすべての準同型の結合イコライザーとします。
4. @thm:aft-initial の証明により、$(E, x)$ は $(X \downarrow G)$ の初期オブジェクトです。

@lem:aft-comma-initial により、$(E, x)$ は $X$ から $G$ へのユニバーサルアローです。 $X$ は任意であったため、$G$ には @thm:adj-universal-arrows による左随伴があります。
:::

::: lean thm:aft-general
:::

この定理は **一般随伴関手の定理** です。この証明では、ソリューション セットのオブジェクトの積にイコライザーとして $F(X)$ を構築します。 @fig:aft-general は手順を示し、各手順が見える場合に実行します。

::: figure fig:aft-general {fig=f6-aft-general width=0.95}
一般随伴関手定理の証明の手順。左: $G$ 上の $X$ のカンマ カテゴリ。対象は射 $X \to G(A)$ であり、$(A, a)$ から $(B, b)$ への射は $G(h) \circ a = b$ との射 $h \colon A \to B$ です。 $G$ は極限を保持するため、解セット $A_1, \dots, A_k$ の積 $P$ には、コンポーネントが $f_i$ である射 $p \colon X \to G(P)$ が付属します。右: ソリューション セットから積 $(P, p)$ まで、$(P, p)$ からそのすべての準同型のイコライザー $(E, x)$ まで、および $(E, x)$ からユニバーサル アロー $(F(X), \eta_X)$ までの 4 つのステップ。プログラムは、$3$ 点上の $29$ トポロジごとに、空間の閉集合の $G$ をそのすべてのサブセットに含めるためにこれらのステップを実行します。各サブセット $A$ の解セットは、$A$ を含む閉セットのセットです。その積はそれらの交差であり、イコライザー ステップはプレオーダーでは何も変更せず、その結果が $A$ のクロージャです。プログラムは、結果が $A$ を含む最小閉集合であること、およびそれが $G$ の左随伴であることを確認します。
:::

左随伴は同型 (@thm:adj-unique) まで一意であるため、その構造は結果には関係ありません。しかし、証拠は存在以上のものを示します。これは、$F(X)$ が解セットのオブジェクトの積への単相性を持っていることを示しています。グループの場合、これは、$S$ 上の無料グループが、$S$ の画像によって生成されたグループの製品のサブグループであることを示します。

## ポーズ

$Q$ を各サブセットが最大の下限を持つポセットとし、$G \colon Q \to P$ をポセット $P$ への単調マップとする。カテゴリとしては、$Q$ は完全であり、$G$ はすべての最大下限を保存するときに制限を正確に保存します。解セット条件は、上記の最初のインスタンスによって成立します。したがって、@thm:aft-general は、$G$ がすべての最大下限を保持する場合に左随伴があることを示します。証明は与える
$$ F(x) = \bigwedge \{ y \in Q : x \le G(y) \} , $$
イコライザー ステップは何も行わないため、カンマ カテゴリ $(x \downarrow G)$ の積です。これは @prop:adj-galois-meets で、$P$ は任意のポーズセットです。空間の閉集合をそのすべてのサブセットに含める場合、@fig:aft-general と同様に、$F$ が閉包になります。

::: algorithm alg:aft-poset (有限ポーズセット間のマップの左随伴 (meet による))
1. 各$x \in P$
2. | $T_x = \{ y \in Q : x \le G(y) \}$、カンマカテゴリ $(x \downarrow G)$ とします。
3. | $m$ を $Q$ の $T_x$ の最大下限とします。存在しない場合は停止します: 左随伴はありません
4. | $x \not\le G(m)$ の場合、停止: 左随伴はありません
5. | $F(x) = m$を入れてください
6. すべての $x$ および $y$ について、$F(x) \le y$ のときに $x \le G(y)$ が正確に発生することを確認します。
:::

::: lean alg:aft-poset
:::

$G$ が最大下限を保持する場合、$G(m)$ は $G(T_x)$ の最大下限となるため、$x \le G(m)$ とステップ 4 は停止しません。この場合、$m$ は $T_x$ の最小要素であるため、@alg:aft-poset は @alg:adj-galois と同じマップを返します。ステップ 2 では、$x$ ごとに $O(|Q|)$ を比較します。ステップ 3 では、`Meet` は、$Q$ の各要素をすべての $T_x$ に対してテストし、$O(|Q|^2)$ の比較を行います。ステップ 6 には $O(|P| \, |Q|)$ 時間がかかるため、アルゴリズム全体には $O(|P| \, |Q|^2)$ 時間がかかります。ここがループです。

```go file=examples/F6/aft/aft.go region=poset
for x := 0; x < P.N; x++ {
    var comma []int
    for y := 0; y < Q.N; y++ {
        if P.Leq[x][G[y]] {
            comma = append(comma, y)
        }
    }
    m, ok := Meet(Q, comma)
    if !ok || !P.Leq[x][G[m]] {
        return nil, false // the meet is not in the comma set
    }
    F[x] = m
}
```

関数 `PreservesMeets` は、定理の反対側をチェックします。つまり、$Q$ のすべてのサブセットを実行し、各最大下限の $G$ を画像の最大下限と比較します。このテストでは、小さな格子間のランダムな単調マップについて、`PreservesMeets` が成立するときに `LeftAdjoint` が正確に成功することを確認します。

::: check chk:aft-general
1. $G \colon \mathsf{Ab} \to \mathsf{Set}$ を忘却関手とし、$S = \{a\}$ とします。 $(S \downarrow G)$ の 2 つのオブジェクトとそれらの間の射を記述します。
2. $G \colon \{0 < 1\} \to \{0 < 1 < 2\}$を$G(0) = 0$と$G(1) = 2$のモノトーンマップとする。カンマ カテゴリ $(x \downarrow G)$ を計算し、左随伴項を見つけます。
3. @thm:aft-general の証明の 2 番目のステップで、積 $(P, p)$ が $\mathcal{D}$ の積 $P$ によって計算されるのはなぜですか?
:::
