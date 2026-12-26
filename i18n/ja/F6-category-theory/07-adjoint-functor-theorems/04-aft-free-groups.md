---
title: 言葉のない自由なグループ
---

忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ には左随伴物、自由群があります。 A3 built it from reduced words (A3, Chapter 11).このセクションでは、何も言葉を使わずに @thm:aft-general によって構築されます。唯一の入力は、セットによって生成されるグループのサイズの境界です。

## サイズの制限

::: proposition prop:aft-size-bound (Size of a generated subgroup)
$H$ をグループ、$T \subseteq H$、$\kappa = \max(|T|, \aleph_0)$ とします。この場合、サブグループ $\langle T \rangle$ には最大でも $\kappa$ 要素が含まれます。
:::

::: proof
@prop:cos-words により、$\langle T \rangle$ の各要素は、$n \ge 0$、$t_i \in T$、および $\epsilon_i = \pm 1$ との積 $t_1^{\epsilon_1} \cdots t_n^{\epsilon_n}$ になります。これらの長さ $n$ の積の集合を $A_n$ とします。 $(T \times \{1, -1\})^n$の画像です。 @thm:crd-hessenberg、$|T \times \{1, -1\}| \le \kappa \cdot \kappa = \kappa$、および $n$、$|A_n| \le \kappa^n = \kappa$ の $n \ge 1$ の誘導によって。 $|A_0| = 1$も。 @thm:crd-union-bound、$|\langle T \rangle| = |\bigcup_n A_n| \le \aleph_0 \cdot \kappa = \kappa$による。
:::

::: lean prop:aft-size-bound
:::

バウンドはどちらの意味でもシャープです。有限で空でない集合上の自由群は可算無限であるため、$\aleph_0$ が必要です。 $\kappa$ の個別要素のセット $T$ は少なくとも $\kappa$ 要素を与えるため、$|T|$ が必要です。

## The free group by the general theorem

A solution set must be a set.最大 $\kappa$ のサイズのグループは適切なクラスを形成しますが、それらのそれぞれは、要素が $|M| = \kappa$ を含む 1 つの固定セット $M$ に含まれるグループと同型です。グループ構造を移動するには、$K$ をグループとし、$\beta \colon K \to A$ をセット $A$ への全単射とします。次に、$a \cdot b = \beta(\beta^{-1}(a) \, \beta^{-1}(b))$ は $A$ をグループにし、$\beta$ を同型写像とします。

::: proposition prop:aft-free-group (無料のグループが存在します)
忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ には左随伴結合があります。
:::

::: proof
カテゴリ $\mathsf{Grp}$ は完了し、$U$ は @prop:lim-grp-creates による制限を維持します。 $S$ をセットとし、$\kappa = \max(|S|, \aleph_0)$ とし、$M$ を $|M| = \kappa$ とセットとします。 $\Sigma$ を、基になるセットが $M$ のサブセットとマップ $f \colon S \to H$ であるグループ $H$ のペア $(H, f)$ のセットとする。 $A \subseteq M$ 上のグループ構造はマップ $A \times A \to A$ なので、$\Sigma$ がセットになります。

$g \colon S \to K$ をグループ $K$ へのマップとし、$K' = \langle g(S) \rangle$ とします。 @prop:aft-size-bound、$|K'| \le \kappa$ により、$K'$ から $M$ のサブセット $A$ への全単射 $\beta$ が存在します。 $K'$ のグループ構造を $A$ に移動し、その結果を $H$ とし、$f = \beta \circ g$ とします。次に、$(H, f) \in \Sigma$、および $\beta^{-1}$ と $K' \to K$ を含む $\varphi$ を含む $g = \varphi \circ f$ です。したがって、$\Sigma$ は $S$ で設定された解であり、@thm:aft-general は左随伴結合を与えます。
:::

::: lean prop:aft-free-group
:::

@thm:aft-general の証明はここで明示的に行うことができます。 $P = \prod_{(H, f) \in \Sigma} H$ とし、$p \colon S \to P$ をコンポーネント $f$ を含むマップとします。 $F = \langle p(S) \rangle \subseteq P$にしましょう。マップ $g \colon S \to K$ の場合は、証明のように $(H, f)$ と $\varphi$ を選択します。すると、$F$ に限定された $\varphi \circ \pi_{(H, f)}$ は、$p(s)$ を $g(s)$ に送る準同型写像になります。 $p(S)$ で一致する 2 つの準同型は、$F$ で一致します。したがって、$(F, p)$ は、$S$ から $U$ へのユニバーサルアローです。

マップ $p$ は 1 対 1 です。 $s \ne t$ の場合、$(H, f) \in \Sigma$ の一部のペアには $H \cong \mathbb{Z}/2$、$f(s) = 1$、$f(t) = 0$ があります。すると、$(H, f)$における$p(s)$と$p(t)$の成分が異なります。

削減された単語の自由グループ $F(S)$ は、$S$ から $U$ への普遍的な矢印でもあります (@thm:pres-universal)。 @thm:adj-unique により、$s$ を $p(s)$ に各文字を送る同型により、$\langle p(S) \rangle$ に同型となります。 2 つの構造は異なるものを示しています。単語は正規形を与え、文章問題を解決します。この積は、自由グループがグループの積に埋め込まれていること、および $F(S)$ の 2 つの異なる要素が、最大 $|S|$ 要素によって生成されたあるグループ内の異なる画像を持っていることを示しています。

@fig:aft-free-group は、有限の場合の解セットを示します。 2 つの要素を含むセットから $S_3$ への $36$ マップがあり、それぞれのイメージが生成するサブグループを通じて因数分解されます。

::: figure fig:aft-free-group {fig=f6-aft-free-group width=0.95}
2 つの要素を含むセットから $S_3$ にマップされ、生成されたサブグループによって並べ替えられます。 $S = \{a, b\}$ からグループ $G$ へのマップ $f$ は、$f(a)$ および $f(b)$ が生成する $G$ のサブグループを通じて考慮されます。左: サブグループ $\langle f(S) \rangle$ を $G$ に含めたこの因数分解。右: ハッセ図による $S_3$ のサブグループ。それぞれのマップの数は $S \to S_3$ で、その画像がそれを生成します。これらの数値は、自明なグループの $1$、オーダー $2$ の 3 つのサブグループのそれぞれの $3$、交互グループ $A_3$ の $8$、および $S_3$ 自体の $18$ です。プログラムは、$36$ マップを実行し、各画像が生成するサブグループを計算し、これらの数値を確認します。また、最大 $3$ の長さの短縮されたワードを評価することにより、生成ペアへの $18$ マップのそれぞれが自由群からのちょうど 1 つの準同型に拡張されていることもチェックします。
:::

## 他の代数でも同じ証明

@prop:aft-free-group の証明には 3 つの事実が使用されます。つまり、圏が完全であること、忘却関手は限界を保持していること、およびセットによって生成された構造には制限されたサイズがあることです。同じ 3 つの事実が他の多くの代数にも当てはまります。

::: proposition prop:aft-abelianization (アーベル化が存在する)
包含 $I \colon \mathsf{Ab} \to \mathsf{Grp}$ には左随伴結合があります。
:::

::: proof
アーベル群の積はアーベル群であり、アーベル群の部分群も同様です。したがって、アーベル群の $\mathsf{Grp}$ の積とイコライザーは $\mathsf{Ab}$ にあり、$\mathsf{Ab}$ は完全なサブカテゴリであるため、それらはそこにある積とイコライザーになります。 @thm:lim-products-equalizers までに、$\mathsf{Ab}$ は完了し、$I$ は制限を保持します。これは、その制限が両方のカテゴリで同じ方法でプロダクトとイコライザーから構築されるためです。

$G$ をグループとします。アーベル群への準同型 $f \colon G \to A$ は、そのイメージ $f(G)$ を通じて因数分解され、最大 $|G|$ 要素を持つアーベル群になります。したがって、基礎となる集合が $G$ の部分集合であるアーベル群 $B$ のペア $(B, f)$ と準同型写像 $f \colon G \to B$ は、$G$ での解集合を形成します。 @thm:aft-general により、$I$ は左随伴結合になります。
:::

::: lean prop:aft-abelianization
:::

@thm:adj-unique により、この左随伴は @prop:adj-abelianization の $G \mapsto G^{\mathrm{ab}}$ になります。同じ引数により、リング $R$ 上の [[free-abelian-group|free abelian group]] および [[free-module|free module]] が与えられます。セット $T$ によって生成されたサブモジュールには、最大で $\max(|T|, |R|, \aleph_0)$ 要素があります。また、自由環と自由モノイドも与えられますが、それらの要素の説明はありません。それぞれの場合において、@thm:aft-general は存在を証明し、別の引数によって正規形が見つかります。

@sec:aft-question の代数は例外です。完全なブール代数には無限演算があり、可算集合によって生成される完全な部分代数には、@thm:aft-gaifman-hales によるサイズの制限がありません。したがって、解セットは存在せず、$\mathbb{N}$ に関する無料の完全なブール代数も存在しません。

## 有限グループ内のソリューション セット

有限グループ $G$ およびセット $\{1, \dots, k\}$ の場合、パッケージ `aft` は、すべてのマップ $f \colon \{1, \dots, k\} \to G$ のサブグループ $\langle f(1), \dots, f(k) \rangle$ をリストします。これらのサブグループは、マップを含めて、$\{1, \dots, k\}$ から $G$ までのマップのソリューション セットを形成します。

::: algorithm alg:aft-solution-set (有限集合から有限群へのマップの解集合)
1. 各マップ $f \colon \{1, \dots, k\} \to G$、オドメーターの順
2. |各 $f(i)$ による左乗算の下で $\{e\}$ の閉包として $H = \langle f(1), \dots, f(k) \rangle$ を計算します。
3. | $H$ がリストにある場合は、そのカウントに $1$ を追加します。それ以外の場合は、$H$ をカウント $1$ でリストに追加します。
:::

::: lean alg:aft-solution-set
:::

有限群では、$g^{-1}$ は $g$ のべき乗であるため、積の下で閉じられた空でない部分集合は部分群です。したがって、ステップ 2 では $\langle f(1), \dots, f(k) \rangle$ を計算します。 $|G|^k$ マップがあり、ステップ 2 ではそれぞれの $O(k \, |G|)$ 積が取得されるため、アルゴリズムは $O(k \, |G|^{k+1})$ 積を取得します。ここがループです。

```go file=examples/F6/aft/aft.go region=solution
for {
    gens := make([]perm.Perm, k)
    for i, j := range f {
        gens[i] = G.Elems[j]
    }
    h := Generated(n, gens)
    key := ""
    for _, s := range h {
        key += s + ";"
    }
    if i, ok := index[key]; ok {
        count[i]++
    } else {
        index[key] = len(subgroups)
        subgroups = append(subgroups, h)
        count = append(count, 1)
    }
    i := 0 // the next map, in the order of an odometer
    for i < k && f[i] == len(G.Elems)-1 {
        f[i] = 0
        i++
    }
    if i == k {
        break
    }
    f[i]++
}
```

テストでは、@fig:aft-solution-set と @fig:aft-free-group の数値をチェックします。 $G = S_3$ および $k = 1$ には、$1, 2, 2, 2, 3$ 次の $5$ サブグループがあります。 $k = 2$ には、カウント $1, 3, 3, 3, 8, 18$ の $6$ サブグループがあります。 $G = S_4$ および $k = 2$ の場合、$576$ マップは次数が $24$ を分割するサブグループを生成し、それらの一部はすべての $S_4$ を生成します。

::: check chk:aft-free-groups
1. $T$ をグループの可算部分集合とします。 $\langle T \rangle$ はどのくらいの大きさになりますか?
2. @prop:aft-free-group の証明で、なぜ $\Sigma$ が $(H, f)$ と $|H| \le \kappa$ のすべてのペアのクラスにならないのでしょうか?
3. グループ全体を生成する画像を持つマップ $\{a, b\} \to \mathbb{Z}/2 \times \mathbb{Z}/2$ はいくつありますか?
:::
